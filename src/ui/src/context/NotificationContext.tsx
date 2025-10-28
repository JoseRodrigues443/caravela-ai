import { createContext, useContext, useEffect, useState, ReactNode } from 'react';

interface NotificationData {
  service_id?: number;
  service_name?: string;
  service_type?: string;
  worker_id?: number;
  success?: boolean;
  data_counts?: Record<string, number>;
  total_items?: number;
  error?: string;
  fetch_time?: string;
}

interface Notification {
  id: string;
  type: string;
  message: string;
  data?: NotificationData;
  timestamp: string;
  read?: boolean;
}

interface NotificationContextType {
  connectionStatus: 'connected' | 'disconnected' | 'connecting';
  notificationPermission: NotificationPermission;
  requestNotificationPermission: () => Promise<NotificationPermission>;
}

const NotificationContext = createContext<NotificationContextType | undefined>(undefined);

interface NotificationProviderProps {
  readonly children: ReactNode;
}

export function NotificationProvider({ children }: NotificationProviderProps) {
  const [connectionStatus, setConnectionStatus] = useState<'connected' | 'disconnected' | 'connecting'>('disconnected');
  const [socket, setSocket] = useState<WebSocket | null>(null);
  const [notificationPermission, setNotificationPermission] = useState<NotificationPermission>('default');

  // Request notification permission
  const requestNotificationPermission = async (): Promise<NotificationPermission> => {
    if ('Notification' in globalThis) {
      const permission = await Notification.requestPermission();
      setNotificationPermission(permission);
      return permission;
    }
    return 'denied';
  };

  // Show OS notification
  const showOSNotification = (notification: Notification) => {
    if ('Notification' in globalThis && notificationPermission === 'granted') {
      const { type, message, data } = notification;
      
      let title = 'Caravela AI';
      let body = message;
      let icon = '/caravela-logo.png';

      // Customize notification based on type
      switch (type) {
        case 'fetch_started':
          title = '🔄 Fetching Data';
          body = `Started fetching data from ${data?.service_name || 'service'}`;
          break;
        case 'fetch_completed':
          title = '✅ Data Fetched';
          body = `Successfully fetched data from ${data?.service_name || 'service'}`;
          if (data?.total_items) {
            body += ` (${data.total_items} items)`;
          }
          break;
        case 'fetch_failed':
          title = '❌ Fetch Failed';
          body = `Failed to fetch data from ${data?.service_name || 'service'}`;
          if (data?.error) {
            body += `: ${data.error}`;
          }
          break;
        default:
          body = message;
      }

      const osNotification = new Notification(title, {
        body,
        icon,
        tag: `caravela-${type}`, // Prevent duplicate notifications of same type
        requireInteraction: false,
        silent: false,
      });

      // Auto-close after 5 seconds
      setTimeout(() => {
        osNotification.close();
      }, 5000);

      console.log('OS notification shown:', { title, body });
    }
  };

  useEffect(() => {
    // Check initial notification permission
    if ('Notification' in globalThis) {
      setNotificationPermission(Notification.permission);
    }

    // Connect to WebSocket
    const connectWebSocket = () => {
      setConnectionStatus('connecting');
      const ws = new WebSocket('ws://localhost:8765/api/ws');

      ws.onopen = () => {
        console.log('WebSocket connected');
        setConnectionStatus('connected');
      };

      ws.onmessage = (event) => {
        try {
          const notification = JSON.parse(event.data);
          const newNotification: Notification = {
            id: `${Date.now()}-${Math.random()}`,
            ...notification,
            read: false,
          };
          
          // Show OS notification instead of storing in state
          showOSNotification(newNotification);
          console.log('Received notification:', newNotification);
        } catch (error) {
          console.error('Failed to parse WebSocket message:', error);
        }
      };

      ws.onclose = () => {
        console.log('WebSocket disconnected');
        setConnectionStatus('disconnected');
        setSocket(null);
        
        // Attempt to reconnect after 5 seconds
        setTimeout(() => {
          connectWebSocket();
        }, 5000);
      };

      ws.onerror = (error) => {
        console.error('WebSocket error:', error);
        setConnectionStatus('disconnected');
      };

      setSocket(ws);
    };

    connectWebSocket();

    // Cleanup on unmount
    return () => {
      if (socket) {
        socket.close();
      }
    };
  }, [notificationPermission]);

  return (
    <NotificationContext.Provider 
      value={{
        connectionStatus,
        notificationPermission,
        requestNotificationPermission
      }}
    >
      {children}
    </NotificationContext.Provider>
  );
}

export function useNotifications() {
  const context = useContext(NotificationContext);
  if (context === undefined) {
    throw new Error('useNotifications must be used within a NotificationProvider');
  }
  return context;
}
