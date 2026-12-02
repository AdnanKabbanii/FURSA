# Security

Passwords are stored as argon2id hashes. Workspace rows are supposed to be readable only by members of that workspace. If you find a way around either of those, I want to hear about it before it is a public write-up.

Do not open a public issue with a working request, a session cookie, or a dump of another user's rows. If the host has private vulnerability reports, use those. Otherwise contact the maintainer directly and give it a few days.

Two things that are bugs if you see them on a server that is not your laptop:

- `GET /api/v1/dev/mail` answers. That route is for development only. Outside development the API is supposed to refuse to start until a real email sender exists, and the dev mailbox should not be there.
- A session cookie without `Secure`, or a cookie that JavaScript can read, on a public HTTPS deployment. Local HTTP on localhost is a different case.

There is no bug bounty. This project does not take payment, and there is no production host behind it yet.

Please still leave secrets out of git. `.env` files are ignored. `services/api/.env.example` is the template, with empty keys.
