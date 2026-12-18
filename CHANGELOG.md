# Changelog

## 0.5.0 (2026-12-18)

Breaking for anyone reading these fields: orders and fills no longer carry the IP address or device id they were placed from.

- `Order.IPAddress`, `Order.DeviceID`, `Fill.IPAddress` and `Fill.DeviceID` are removed. The exchange stops sending `ip_address` and `device_id` on orders (`Orders.List`, `Orders.All`, `Orders.Get`, `Orders.Place`, `Orders.PlaceBatch`, `stx.OrdersChannel`) and on fills (`Portfolio.Fills`, `Portfolio.AllFills`, `stx.FillsChannel`), and so on `stx.AccountChannel`, which relays both. An exchange that still sends them is read as before; the two fields are ignored.
- `OrderRequest.DeviceID` stays: an order can still send a device id, and the exchange records it. Orders placed through the SDK are unchanged.

## 0.4.1 (2026-12-17)

- `stx.UserInfoChannel` is deprecated. The `user_info` channel is for the member's own STX app: the exchange refuses the join on API-key and OAuth connections, with a `*stx.ChannelError` matching `stx.ErrUnauthorized` or `stx.ErrInsufficientScope`. An exchange on an earlier release still serves it. For your name and ids use `Account.Me`. See https://docs.stxapp.io/sdks/go/websockets/

## 0.4.0 (2026-12-01)

Create spread markets on basketball and football games:

- `Markets.Create` takes spreads alongside player stat lines, in the same call. A spread sets only `Rule` and `Line`, such as `stx.NewMarket{Rule: stx.RuleSpread, Line: -6.5}`, and is sent as `{"rule", "line"}`. The line is the home team's spread and ends in `.5`. See https://docs.stxapp.io/sdks/go/create-markets/#spreads
- Rules: `stx.RuleSpread` (full game, overtime included), `stx.RuleSpreadFirstHalf`, `stx.RuleSpreadSecondHalf` (basketball only) and `stx.RuleSpreadQuarter1` to `stx.RuleSpreadQuarter4`. `stx.SpreadRules` lists them and `stx.IsSpreadRule` checks one.
- `stx.IsValidSpreadLine` checks a spread line: `-6.5` and `4.5` pass, `-6` and `0` do not. With `Validate: true` each spread's line is checked before sending, and a list without player stat lines no longer reads the event's players.
- `MarketType.CanCreateOn(eventType)` says whether `Markets.Create` takes a rule on an event type, from the new `MarketTypeEventType.PartnerCreate`. An exchange that does not create spreads yet answers each one `rejected` with `unsupported_rule`.
- `NewMarket.PlayerID` and `NewMarket.Stat` are left out of the request when empty.
- A market whose `Line` is NaN or infinite comes back `rejected` with `invalid_line` without being sent; the other markets in the call still go out.

## 0.3.1 (2026-11-18)

- Code written for 0.2.x compiles and runs again. `Client.SupportsFillMode`, `stx.FeatureOrdersPostOnly` and `stx.FeatureOrdersFillOrKill` are back, deprecated. `SupportsFillMode` no longer checks anything: it returns true without a request, so send the order and handle an error matching `stx.ErrNotAvailable`. `Client.Capabilities` lists `orders.post_only` and `orders.fill_or_kill` again, always as nil (not known), since the exchange does not publish which fill modes it takes.
- An exchange without fill modes may place a post-only or fill-or-kill order as a normal limit order instead of rejecting it. Check the placed order's `FillMode` and cancel it when it is not the mode you sent. See https://docs.stxapp.io/sdks/go/trading/#post-only-and-fill-or-kill

## 0.3.0 (2026-11-18)

- Post-only and fill-or-kill orders are sent as they are, and the exchange decides. Where a mode is not enabled the exchange rejects the order and the call returns a `*stx.NotAvailableError` (`orders.post_only` or `orders.fill_or_kill`, matching `stx.ErrNotAvailable`), as before. The client no longer asks `GET /api_version` before sending one. An exchange on a release from before fill modes places the order as a normal limit order. Which exchanges offer each mode: https://docs.stxapp.io/concepts/order-types/
- Breaking: `Client.SupportsFillMode`, `stx.FeatureOrdersPostOnly` and `stx.FeatureOrdersFillOrKill` are removed, and `Client.Capabilities` no longer reports `orders.post_only` or `orders.fill_or_kill`.

## 0.2.1 (2026-11-17)

- `APIError.Reference` on a request blocked by the firewall in front of the API is now the request's id from the `x-amz-cf-id` response header, the value support looks the block up by. 0.2.0 returned the firewall's placeholder text instead.

## 0.2.0 (2026-11-17)

Post-only and fill-or-kill orders:

- `OrderRequest.FillMode` takes `stx.PostOnly` (rest only as a maker) or `stx.FillOrKill` (fill in full or not at all) on a limit order, through `Orders.Place` and `Orders.PlaceBatch`. See https://docs.stxapp.io/sdks/go/trading/#post-only-and-fill-or-kill
- Before sending either mode the client checks, once per client, that the exchange offers it (`GET /api_version` lists it in `features`). Where it does not, the call returns a `*stx.NotAvailableError` (`orders.post_only` or `orders.fill_or_kill`, matching `stx.ErrNotAvailable`) and sends nothing, so the order is never placed as a normal one. `Client.SupportsFillMode` asks up front, and `Client.Capabilities` reports both features.
- A post-only order that would have matched returns a `*stx.PostOnlyWouldMatchError` (`Reason` `auto_matching` with the cancelled `Order`, or `match_with_self`), matching `stx.ErrPostOnlyWouldMatch` and `stx.ErrRejected`. A market that does not take the mode, such as a combination market, returns an error matching `stx.ErrFillModeNotAllowed`.

Blocked requests:

- A request refused by the firewall in front of the API matches `stx.ErrBlocked` and `stx.ErrRestrictedJurisdiction` or `stx.ErrUnusualNetwork`, with `APIError.Code`, `APIError.Message` and the new `APIError.Reference`; it is never retried. A firewall 429 matches `stx.ErrRateLimited` and carries `Reference`.
- A 403 with no JSON body matches `stx.ErrBlocked` (`Code` `blocked`) with a message about the `User-Agent` header the API requires.
- A 429 whose `Retry-After` is longer than `RetryPolicy.MaxBackoff` is no longer retried early: the error is returned with `RetryAfter`, as documented.

New generated fields: `Order.FillMode`, `Market.RulesVersion` and `Market.MarketRulesPdfURL`.

## 0.1.0 (2026-11-12)

First release.

- `stx.New` with functional options, credential profiles in `~/.stx/credentials`, environment variables and the published environments.
- Ed25519 request signing with an API key from PEM text, a PEM file or any `crypto.Signer`.
- Retries for idempotent calls and rate limits, honoring `Retry-After`.
- Typed errors (`*stx.APIError`, `*stx.NotAvailableError`, `*stx.TransportError`) and sentinels for `errors.Is`.
- `stx.Decimal` for money and quantities, exact through JSON.
- Paging with `iter.Seq2` iterators.
- Every REST operation: `client.Account` (identity, balance, positions, profile, terms), `client.Markets` (list, get, market types), `client.Events` (list, players), `client.Orders` (place, batch place, get, list, cancel, batch cancel, cancel all), `client.Portfolio` (fills, settlements, per-market stats, deposits, withdrawals, adjustments, fees, loyalty) and `client.Leaderboard`.
- `Client.Capabilities` reports which features an exchange has; calls to a missing feature return an error matching `stx.ErrNotAvailable`.
- Creating markets: `Markets.Create` (up to 25 per call, dry run, local validation) and `Events.StatsFor`.
- Package `oauth`: app tokens (client credentials, cached and renewed before expiry), member connect (authorization code with PKCE, refresh with rotation, revocation, introspection), memory and file token stores, scopes, pending terms, dynamic client registration and sign in with STX (OpenID Connect with ID token verification).
- `client.Stream`: one WebSocket connection for every documented channel, with typed messages, automatic reconnect and rejoin, and the cancel-on-disconnect ping kept healthy.
- `Stream.AccountView`: a live copy of your balance, open orders, fills and positions.
- Combos over the stream: `ComboPlayer` (request quotes, accept, cash out) and `ComboMaker` (receive requests, quote), also through `client.Combos`.
- `Stream.OrderSlip`: the cost of an order before you place it.
- Examples for linking a member's STX account to your app's own accounts (`examples/connect-account`), signing in with STX (`examples/sign-in-with-stx`), using STX through a login service (`examples/login-service`), streaming, combos and creating markets.
- `examples/quickstart`: checks your key, lists markets, reads your balance and positions, and with `-place-order` places and cancels a 1-cent order.
