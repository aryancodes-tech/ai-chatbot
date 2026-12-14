// chatRoute is the backend endpoint that accepts { text } and returns { text }.
export const chatRoute = "/chat";

// modelName is the model shown in the page header.
export const modelName = "grok-4.3";

// roleUser marks a message sent from the page.
export const roleUser = "user";

// roleGrok marks a reply from the API.
export const roleGrok = "grok";

// rolePending marks a reply that has not arrived yet.
export const rolePending = "pending";

// roleError marks a failed request.
export const roleError = "error";

// emptyReplyMessage is shown when the API returns no text.
export const emptyReplyMessage = "The API did not return a reply.";

// unreachableMessage is shown when the request cannot reach the API.
export const unreachableMessage = "The API is not reachable. Start the server, then try again.";
