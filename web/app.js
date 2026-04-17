// OpenCode Web Client
let ws = null;
let currentSessionId = null;
let sessions = [];

// Connect to WebSocket
function connect() {
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    const wsUrl = `${protocol}//${window.location.host}/ws`;
    
    ws = new WebSocket(wsUrl);
    
    ws.onopen = () => {
        console.log('WebSocket connected');
        updateStatus('connected');
        loadSessions();
    };
    
    ws.onmessage = (event) => {
        const data = JSON.parse(event.data);
        handleWSMessage(data);
    };
    
    ws.onclose = () => {
        console.log('WebSocket disconnected');
        updateStatus('disconnected');
        setTimeout(connect, 3000); // Reconnect after 3 seconds
    };
    
    ws.onerror = (error) => {
        console.error('WebSocket error:', error);
        updateStatus('disconnected');
    };
}

// Handle WebSocket messages
function handleWSMessage(data) {
    switch (data.type) {
        case 'sessions_list':
            sessions = data.payload.sessions;
            renderSessions();
            break;
            
        case 'session_created':
            currentSessionId = data.payload.id;
            console.log('Session created with ID:', currentSessionId);
            loadSessions();
            addMessage('assistant', 'Session created! How can I help you?');
            enableInput();
            // Update input placeholder
            document.getElementById('messageInput').placeholder = 'Ask me to read, edit, or analyze code...';
            break;
            
        case 'messages':
            renderMessages(data.payload.messages);
            break;
            
        case 'processing_started':
            showLoading();
            break;
            
        case 'prompt_result':
            hideLoading();
            addMessage('assistant', data.payload.content);
            enableInput();
            break;
            
        case 'processing_complete':
            hideLoading();
            enableInput();
            break;
            
        case 'error':
            hideLoading();
            showError(data.payload.message);
            enableInput();
            break;
    }
}

// Update connection status
function updateStatus(status) {
    const statusEl = document.getElementById('status');
    statusEl.className = 'status ' + status;
    statusEl.textContent = status === 'connected' ? 'Connected' : 'Disconnected';
}

// Load sessions
function loadSessions() {
    if (ws && ws.readyState === WebSocket.OPEN) {
        ws.send(JSON.stringify({ type: 'list_sessions' }));
    }
}

// Render sessions list
function renderSessions() {
    const list = document.getElementById('sessionsList');
    list.innerHTML = sessions.map(s => `
        <div class="session-item ${s.id === currentSessionId ? 'active' : ''}" 
             onclick="selectSession('${s.id}')">
            <div style="font-weight: 500;">${s.title || 'Untitled Session'}</div>
            <div style="font-size: 11px; opacity: 0.7; margin-top: 4px;">${s.directory || '/'}</div>
        </div>
    `).join('');
}

// Select a session
function selectSession(sessionId) {
    console.log('Selecting session:', sessionId);
    currentSessionId = sessionId;
    renderSessions();
    loadMessages();
    enableInput();

    // Update input placeholder
    document.getElementById('messageInput').placeholder = 'Ask me to read, edit, or analyze code...';

    console.log('Session selected, currentSessionId:', currentSessionId);
}

// Load messages for current session
function loadMessages() {
    if (!currentSessionId) return;
    
    if (ws && ws.readyState === WebSocket.OPEN) {
        ws.send(JSON.stringify({
            type: 'get_messages',
            payload: { session_id: currentSessionId }
        }));
    }
}

// Render messages
function renderMessages(messages) {
    const messagesEl = document.getElementById('messages');
    messagesEl.innerHTML = messages.map(m => `
        <div class="message ${m.role}">
            <div class="message-role">${m.role}</div>
            <div class="message-content">${escapeHtml(m.content)}</div>
        </div>
    `).join('');
    scrollToBottom();
}

// Add a message to the UI
function addMessage(role, content) {
    const messagesEl = document.getElementById('messages');
    
    // Remove empty state if present
    const emptyState = messagesEl.querySelector('.empty-state');
    if (emptyState) emptyState.remove();
    
    const messageDiv = document.createElement('div');
    messageDiv.className = `message ${role}`;
    messageDiv.innerHTML = `
        <div class="message-role">${role}</div>
        <div class="message-content">${escapeHtml(content)}</div>
    `;
    messagesEl.appendChild(messageDiv);
    scrollToBottom();
}

// Create new session
function createNewSession() {
    console.log('[createNewSession] Button clicked');
    console.log('[createNewSession] WebSocket state:', ws ? ws.readyState : 'null');

    // Check WebSocket first
    if (!ws || ws.readyState !== WebSocket.OPEN) {
        console.error('[createNewSession] WebSocket not connected!');
        alert('WebSocket not connected. Please refresh the page and try again.');
        return;
    }

    const title = prompt('Session title:', 'New Session');
    if (!title) {
        console.log('[createNewSession] User cancelled title prompt');
        return;
    }

    const directory = prompt('Working directory:', '/Users/brsenthuraman/Documents/codeloom/session');
    if (!directory) {
        console.log('[createNewSession] User cancelled directory prompt');
        return;
    }

    console.log('[createNewSession] Creating session:', { title, directory });

    try {
        ws.send(JSON.stringify({
            type: 'create_session',
            payload: {
                title: title,
                directory: directory,
                project_id: 'default'
            }
        }));
        console.log('[createNewSession] Session creation request sent successfully');
    } catch (error) {
        console.error('[createNewSession] Error sending request:', error);
        alert('Error creating session: ' + error.message);
    }
}

// Send message
function sendMessage() {
    const input = document.getElementById('messageInput');
    const message = input.value.trim();

    console.log('sendMessage called, message:', message, 'currentSessionId:', currentSessionId);

    if (!message) {
        console.log('No message entered');
        return;
    }

    // Check if session exists
    if (!currentSessionId) {
        console.log('No session selected');
        alert('Please create a session first by clicking "+ New Session"');
        return;
    }

    // Check WebSocket connection
    if (!ws || ws.readyState !== WebSocket.OPEN) {
        console.log('WebSocket not connected, state:', ws ? ws.readyState : 'null');
        alert('Not connected to server. Please refresh the page.');
        return;
    }

    // Add user message to UI
    addMessage('user', message);
    input.value = '';

    // Send to server
    console.log('Sending prompt to server...');
    ws.send(JSON.stringify({
        type: 'prompt',
        payload: {
            session_id: currentSessionId,
            message: message,
            agent: 'build'
        }
    }));
    console.log('Prompt sent');
}

// Handle enter key
function handleKeyPress(event) {
    if (event.key === 'Enter' && !event.shiftKey) {
        event.preventDefault();
        sendMessage();
    }
}

// UI helpers
function enableInput() {
    // Input is always enabled now
}

function disableInput() {
    // Input is always enabled now
}

function showLoading() {
    const messagesEl = document.getElementById('messages');
    const loading = document.createElement('div');
    loading.className = 'loading';
    loading.id = 'loading';
    loading.textContent = 'AI is thinking...';
    messagesEl.appendChild(loading);
    scrollToBottom();
}

function hideLoading() {
    const loading = document.getElementById('loading');
    if (loading) loading.remove();
}

function showError(message) {
    const messagesEl = document.getElementById('messages');
    const error = document.createElement('div');
    error.className = 'error';
    error.textContent = 'Error: ' + message;
    messagesEl.appendChild(error);
    scrollToBottom();
}

function scrollToBottom() {
    const messagesEl = document.getElementById('messages');
    messagesEl.scrollTop = messagesEl.scrollHeight;
}

function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

// Initialize
connect();
