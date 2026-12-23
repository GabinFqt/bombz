// Session storage utility for persisting game session data
const SESSION_STORAGE_KEY = 'bombs_session';

class SessionStorage {
    /**
     * Save session data to localStorage
     * @param {string} sessionId - The game session ID
     * @param {string} hostId - The host player ID
     * @param {string} playerId - The current player ID
     * @param {string} playerName - The current player name
     * @param {boolean} isHost - Whether the current player is the host
     */
    static saveSession(sessionId, hostId, playerId = null, playerName = null, isHost = false) {
        const sessionData = {
            sessionId,
            hostId,
            playerId,
            playerName,
            isHost,
            timestamp: Date.now()
        };
        
        try {
            localStorage.setItem(SESSION_STORAGE_KEY, JSON.stringify(sessionData));
        } catch (error) {
            console.error('Failed to save session to localStorage:', error);
        }
    }
    
    /**
     * Load session data from localStorage
     * @returns {Object|null} Session data object or null if not found
     */
    static loadSession() {
        try {
            const data = localStorage.getItem(SESSION_STORAGE_KEY);
            if (!data) {
                return null;
            }
            
            return JSON.parse(data);
        } catch (error) {
            console.error('Failed to load session from localStorage:', error);
            return null;
        }
    }
    
    /**
     * Clear session data from localStorage
     */
    static clearSession() {
        try {
            localStorage.removeItem(SESSION_STORAGE_KEY);
        } catch (error) {
            console.error('Failed to clear session from localStorage:', error);
        }
    }
    
    /**
     * Check if a session exists in localStorage
     * @returns {boolean} True if session exists, false otherwise
     */
    static hasSession() {
        try {
            return localStorage.getItem(SESSION_STORAGE_KEY) !== null;
        } catch (error) {
            console.error('Failed to check session in localStorage:', error);
            return false;
        }
    }
    
    /**
     * Update specific session fields without overwriting the entire session
     * @param {Object} updates - Object with fields to update
     */
    static updateSession(updates) {
        const currentSession = this.loadSession();
        if (!currentSession) {
            return;
        }
        
        const updatedSession = {
            ...currentSession,
            ...updates
        };
        
        try {
            localStorage.setItem(SESSION_STORAGE_KEY, JSON.stringify(updatedSession));
        } catch (error) {
            console.error('Failed to update session in localStorage:', error);
        }
    }
}


