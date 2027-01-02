# ADR 0015: Webhooks and `mesail listen` for email events

- Status: Accepted as a design. **`mesail listen` is built. Webhooks are
  planned, not built:** no app, route or setting of the webhooks exists yet.
- Date: 2026-12-31
- Deciders: the President. On 2026-12-31 the President answered the six
  open choices of the webhook plan (MESAIL-166, epic MESAIL-142) with "all
  recommended", which is choice A in all six.
- Amends: [ADR 0007](0007-on-premise-first.md) section 2 (which hosts
  Mesail may connect to).
- Text: [CONTRACTS.md](../mesail/CONTRACTS.md) "webhooks" (routes, models,
  signature, sending, address check), [EVENTS.md](../mesail/EVENTS.md)
  section 8, [DOMAIN.md](../mesail/DOMAIN.md) section 5,
  [SPEC.md](../mesail/SPEC.md) AC-WH.

## Context

A program should learn about new email without asking again and again.
Services already publish events inside the server, but none can send them to
a program of the owner's choice. MESAIL runs on the owner's own machines and
connects only to hosts that are named (ADR 0007). A webhook is an address
that Mesail calls when something changes.

## The six decisions (the President, 2026-12-31)

1. **Order.** `mesail listen` comes first. It uses the live stream that
   exists. Webhooks come after the joint release.
2. **Content.** A delivery holds ids only. No subject, sender, recipient,
   text or file name.
3. **Whose mail.** Each person gets events only about their own email. A
   DomainAdmin and an Operator get no events about another person.
4. **Hosts.** The Operator lists the allowed hosts. The DomainAdmin picks
   from that list.
5. **Agents.** An agent may not create a webhook. A person creates it. An
   agent may listen and read.
6. **Receivers.** Public hosts, plus private networks that the Operator
   names.

Also decided by the plan: webhooks are **off by default in every domain**,
and each delivery is signed.

## Design

- A new app `apps/webhooks` with its own data sends the deliveries. It is
  not part of `notify`, so a slow receiver cannot block push notices.
- It receives events from `messaging` and `directory`, of ids only. It never
  receives message text: `messaging` publishes a new event `email.activity`
  for it (EVENTS section 8). This differs from the plan, section 3.4.
- One server key pair (Ed25519) signs every delivery. There is no password
  per webhook to show, store or leak.
- The address is checked when it is added, when it is resumed and at every
  send.
- A domain or host that is turned off and on again does not restart an old
  webhook.
- The person is checked before every send. When the check cannot be made,
  nothing is sent.
- `mesail listen` needs no public address. It reads the existing stream. After
  it opens the stream it catches up: it lists the conversations, calls
  `messaging/sync` for those that changed and prints what it missed. It keeps
  the last seen ids, change positions and times in
  `~/.config/mesail/listen.json`, with the server address and username they
  belong to, and nothing of a message. The first run, or a file that cannot be
  used, starts from that moment and prints nothing old. When the server cannot
  be reached, it tries again with growing waits (10 seconds, doubled up to one
  minute) and catches up. When the waits would pass 10 minutes, it ends with
  exit 8.
- A running `mesail listen` does not count as the person being active: the
  server leaves event streams out of presence, so phone notices keep coming.
- Chat has no webhooks: after ADR 0011 the server cannot read chat.

## Release conditions

- No release lets a domain turn webhooks on unless the password check
  (slice H19) is in it.
- No release holds both the agent sign-in and webhooks unless webhooks
  refuse agent sessions (slice H15).
- The agent sign-in design (command line slice S10) must meet the "Agent
  sessions" rules of CONTRACTS "webhooks".

## Slice order (differs from the plan, section 6)

- The `identity` part of H19 (the password proof route) and the proof check
  in `webhooks` are built after H1 and **before H5 and H6**, which need them.
- H9 also changes `messaging` code (it publishes `email.activity`) and
  `notify` (the notification kind `webhook`, H16 shows it). Split H9 if it
  is too big for one slice.

## Rejected

- Webhooks before the joint release (the release would wait).
- Subject, sender or full text in a delivery.
- Domain-wide or channel events for a DomainAdmin.
- Any public host chosen by a DomainAdmin or a member.
- An agent creating a webhook, with or without a confirmation screen.
- Any private address as a receiver.
- A new long-life key type only for listening.
- Message queue products (ADR 0013).

## Consequences

- Mail signals (that an email arrived, and when) can leave the server, only
  to hosts that both the Operator and the DomainAdmin allowed.
- A program that can already read a mail can still copy it elsewhere. These
  rules stop the **server** from sending and make each webhook visible.
- Email to a channel sends no event, because it has no member list.
- If `webhooks` is down for more than about 66 minutes, events become dead
  letters in the producer until an Operator sends them again.

## Choices the plan did not state

The six decisions do not settle these. The text takes the safest form. The
President or the owner of a later slice may change one only by changing this
ADR.

1. Receivers use port 443 only.
2. Private networks are a deployment setting, not an API route, so a stolen
   Operator session cannot open the internal network. Each named network is
   given with a prefix length of 16 or more (IPv4) or 48 or more (IPv6).
3. Mesail's own cluster and host networks are refused even when they lie
   inside a named network. With a private network named, the host networks
   must be named too.
4. A change that widens sending (turn a domain on, add a host) needs the
   password check too, not only adding and resuming a webhook.
5. The password is typed to `identity` only. `webhooks` gets a short signed
   proof, never the password.
6. A webhook stopped by ended sessions, a disallowed host or a refused
   address does not start again by itself. Its owner resumes it.
7. A removed or disabled person's webhooks and kept events are deleted.
8. An agent session sees only the host of a webhook, not its path.
9. At most 10,000 kept events per webhook; at most 5 test calls per minute.
10. The webhooks network rule allows TCP 443 to public addresses and to the
    named private networks. Host names are enforced by the app, because
    K3s network rules work with addresses.
11. The "paused" notice is a `notify` notification of kind `webhook`.
12. The route `GET /api/v1/webhooks/hosts` (Operator) exists, so the list
    can be read before it is changed.
13. `webhooks` gets ids-only events, so a fault in the one app that calls
    outside cannot send mail text. The plan had it receive `message.created`
    with the text. Slices H7, H9, H11 and H12 build `email.activity`; H9 then
    also changes `messaging` code, and H11 needs no list of email
    conversations.
14. An agent session is refused every other change that sets up a lasting
    data flow or keeps access, and its token carries only `mesail-member`.
15. An inactive domain stops its webhooks (`domain_inactive`).
