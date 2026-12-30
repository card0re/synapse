import { createContext, useCallback, useContext, useEffect, useRef, useState } from "react";
import { flushSync } from "react-dom";
import { WS_URL } from "@/lib/api"

interface WSContextType {
    send: (payload: object) => boolean;
    lastMessage: any | null;
    reconnects: number;
}

const WebSocketContext = createContext<WSContextType>({ send: () => false, lastMessage: null, reconnects: 0 });

export const WebSocketProvider = ({ children }: { children: React.ReactNode }) => {
    const socketRef = useRef<WebSocket | null>(null);
    const [lastMessage, setLastMessage] = useState<any | null>(null);
    const [reconnects, setReconnects] = useState(0);

    useEffect(() => {
        const userId = localStorage.getItem("userId");
        const token = localStorage.getItem("token");

        if (!userId || !token) return;

        let timer: ReturnType<typeof setTimeout>;
        let delay = 1000;
        let opened = false;
        let stopped = false;

        const connect = () => {
            const socket = new WebSocket(`${WS_URL}/ws`, ["bearer", token]);
            socketRef.current = socket;

            socket.onopen = () => {
                delay = 1000;
                if (opened) setReconnects(n => n + 1);
                opened = true;
            };

            socket.onmessage = (event) => {
                const data = JSON.parse(event.data);
                flushSync(() => setLastMessage(data));
            };

            socket.onclose = () => {
                if (stopped) return;
                timer = setTimeout(connect, delay);
                delay = Math.min(delay * 2, 30000);
            };
        };

        connect();

        return () => {
            stopped = true;
            clearTimeout(timer);
            socketRef.current?.close();
        };
    }, []);

    const send = useCallback((payload: object) => {
        const socket = socketRef.current;
        if (socket?.readyState !== 1) return false;
        socket.send(JSON.stringify(payload));
        return true;
    }, []);

    return (
        <WebSocketContext.Provider value={{ send, lastMessage, reconnects }}>
            {children}
        </WebSocketContext.Provider>
    );
};

export const useWebSocket = () => useContext(WebSocketContext);
