import { useEffect, useLayoutEffect, useRef, useState } from "react";
import {
  chatRoute,
  emptyReplyMessage,
  modelName,
  roleError,
  roleGrok,
  rolePending,
  roleUser,
  unreachableMessage,
} from "./constants.js";

// App is the chat page. It keeps the thread on screen and sends only the latest message.
export function App() {
  const [turns, setTurns] = useState([]);
  const [draft, setDraft] = useState("");
  const [sending, setSending] = useState(false);
  const messageRef = useRef(null);
  const latestRef = useRef(null);

  useLayoutEffect(() => {
    const node = messageRef.current;
    if (!node) {
      return;
    }
    node.style.height = "auto";
    node.style.height = node.scrollHeight + "px";
  }, [draft]);

  useEffect(() => {
    latestRef.current?.scrollIntoView({ block: "end" });
  }, [turns]);

  // send posts text to the API and appends the reply under nextTurns.
  async function send(nextTurns, text) {
    setSending(true);
    setTurns([...nextTurns, { role: rolePending }]);

    try {
      const response = await fetch(chatRoute, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ text }),
      });
      const body = await response.json().catch(() => ({}));
      if (!response.ok || typeof body.text !== "string" || body.text.length === 0) {
        const detail = typeof body.error === "string" && body.error.length > 0
          ? body.error
          : emptyReplyMessage;
        setTurns([...nextTurns, { role: roleError, text: detail }]);
      } else {
        setTurns([...nextTurns, { role: roleGrok, text: body.text }]);
      }
    } catch (_error) {
      setTurns([...nextTurns, { role: roleError, text: unreachableMessage }]);
    }

    setSending(false);
    messageRef.current?.focus();
  }

  function onSubmit(event) {
    event.preventDefault();
    const text = draft.trim();
    if (text.length === 0 || sending) {
      return;
    }
    const nextTurns = [...turns, { role: roleUser, text }];
    setDraft("");
    setTurns(nextTurns);
    send(nextTurns, text);
  }

  function onKeyDown(event) {
    if (event.key === "Enter" && !event.shiftKey) {
      event.preventDefault();
      event.currentTarget.form?.requestSubmit();
    }
  }

  function startNewChat() {
    if (sending) {
      return;
    }
    setTurns([]);
    setDraft("");
    messageRef.current?.focus();
  }

  function retry() {
    if (sending) {
      return;
    }
    const withoutError = turns.filter((turn) => turn.role !== roleError && turn.role !== rolePending);
    const lastUser = [...withoutError].reverse().find((turn) => turn.role === roleUser);
    if (!lastUser) {
      return;
    }
    send(withoutError, lastUser.text);
  }

  const draftIsEmpty = draft.trim().length === 0;

  return (
    <div className="app">
      <header className="top">
        <div>
          <h1 className="brand">Grok</h1>
          <p className="model">{modelName}</p>
        </div>
        {turns.length > 0 ? (
          <button type="button" className="new-chat" onClick={startNewChat} disabled={sending}>
            New chat
          </button>
        ) : null}
      </header>

      <main className="thread">
        {turns.length === 0 ? (
          <div className="empty">
            <h2>Ask Grok</h2>
            <p>Replies come from the API on this machine.</p>
          </div>
        ) : null}
        {turns.map((turn, index) => (
          <Turn key={index} turn={turn} onRetry={retry} />
        ))}
        <div ref={latestRef} />
      </main>

      <div className="composer">
        <form onSubmit={onSubmit}>
          <label className="sr" htmlFor="message">
            Message
          </label>
          <textarea
            id="message"
            ref={messageRef}
            rows={1}
            placeholder="Message Grok"
            value={draft}
            disabled={sending}
            onChange={(event) => setDraft(event.target.value)}
            onKeyDown={onKeyDown}
          />
          <button className="send" type="submit" disabled={sending || draftIsEmpty}>
            {sending ? "Sending" : "Send"}
          </button>
        </form>
      </div>
    </div>
  );
}

// Turn renders one user message, model reply, pending line, or error.
function Turn({ turn, onRetry }) {
  if (turn.role === rolePending) {
    return (
      <article className="turn grok">
        <p>Grok is writing</p>
      </article>
    );
  }

  if (turn.role === roleError) {
    return (
      <article className="turn error">
        <p>{turn.text}</p>
        <button type="button" className="retry" onClick={onRetry}>
          Try again
        </button>
      </article>
    );
  }

  const name = turn.role === roleUser ? "You" : "Grok";
  return (
    <article className={"turn " + turn.role}>
      <span className="who">{name}</span>
      <p>{turn.text}</p>
    </article>
  );
}
