## The program
A logistics company's workers call a partner's API with an access token from the partner's identity provider. A worker whose token has expired calls `Refresh`, and concurrent refreshes share one request. `run` plays three workers whose tokens expire at 0ms, 150ms and 350ms, while the ops team rotates the client secret at 100ms.

## Questions
1. What does it print? Which workers share a refresh?
2. C asks for a token at 350ms, while B's refresh is in flight. Why doesn't it share B's refresh?
3. The identity provider revokes the last token it issued whenever it issues a new one. What does that mean for B, and what would happen as more workers come and go like this?
4. Fix it so that C shares B's refresh, and say what it prints then.
