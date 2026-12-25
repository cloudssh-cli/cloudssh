# Using cloudssh

## Signing in

cloudssh uses the standard AWS credential chain (`--profile`, `AWS_PROFILE`, SSO, environment keys, instance role) and always shows how it is signed in at the top (`Auth: SSO (prod)`, `environment keys`, `instance role`, ...). If you use environment keys or a role there is nothing to set up.

If it cannot sign in (profile not found, no credentials yet, expired SSO session) the app still starts. It explains what is missing and opens the **Profiles** screen, a table of the profiles on your machine (auth type, region, details): pick one with `enter`, or press `r` to try again after `aws sso login` in another terminal. With no profiles at all it says so kindly and tells you how to create one. You can switch profile at any time with `p`.

## Keys

Start on a specific screen with `--view dashboard|ec2|ecs|eks|asg|vpc`. Press `?` in the app for the full list of keys, including the sort key of every column on the current screen.

| Key | Action |
|---|---|
| `d` `0` | dashboard |
| `1`–`5` | EC2 · ECS · EKS · ASG · VPC (each view keeps its own drill-down stack) |
| `↑↓` `j k` · `pgup pgdn` · `g G` | move |
| `enter` | drill into the row (ASG → instances, VPC → subnets → instances, ECS cluster → services → tasks → instance, EKS cluster → node groups → instances); on instances, SSH |
| `esc` `[` · `]` | clear search, then go back one level inside the view (`[` goes back, `]` forward again) |
| `-` | toggle between this view and the previous one |
| `{` `}` | back / forward through the views you visited (dashboard, EC2, ECS, …), like a browser |
| `S` | SSH dialog: user, private/public IP, command preview, and a *Method* choice (`tab` to the row, `←/→` to change) to connect with [EC2 Instance Connect](connecting.md#ec2-instance-connect) instead of your own key, and a *Route* choice to go through [SSM Session Manager](connecting.md#ssm-session-manager) |
| `/` `f` `s` | search loaded rows. One syntax for search and filters: a space or `&` is AND, `\|` or `,` is OR, `!a` is NOT, `( )` groups. A space separates whole conditions, each evaluated on its own and ANDed: `web\|api !canary` = (web or api) and not canary; inside one condition `&` binds tighter than `\|` (`↑↓` in the box recall previous searches). The first page shows at once, the next few load in the background, and opening search loads more; the title shows `[25+]` while pages remain |
| `F` | server-side filters: every filter (name, state, type, AZ, IPs, ASG, …) is listed, fill in the ones you want; the same syntax as search (below); `R` resets them all |
| `shift`+letter | sort by a column, again to reverse (letters listed in `?`) |
| `r` · `R` | refresh · reset filters, search and sort to defaults |
| `n` `shift+→` | load next page |
| `p` | profiles: switch the sign-in profile at any time (`enter` uses it, `esc` goes back) |
| `?` | help |
| `q` | quit |

## Searching and filtering

The search box (`/`) and the filter dialog (`F`) understand the same small language. Search matches the rows already loaded; filters are sent to AWS where possible and always re-checked on what comes back, so every form below is exact.

| Write | Meaning |
|---|---|
| `web` | contains `web` (case-insensitive for search; filters follow what the field supports) |
| `web&api` | `web` **and** `api` |
| `web\|api` or `web,api` | `web` **or** `api` |
| `!canary` | **not** `canary` |
| `web&(api\|db)` | `web` and either `api` or `db` |
| `web api` | a space separates **whole conditions**, each evaluated on its own, then ANDed |
| `web\|api !canary` | (`web` or `api`) and not `canary` |
| `web&api\|db` | (`web` and `api`) or `db`: inside one condition `&` binds tighter than `\|` |
| `web \| api` | spaces next to `&`, `\|`, `!` or a bracket are ignored |

Think of every space as an invisible pair of parentheses. `!` applies to the one term or group right after it: `!(a\|b)` means neither.

**Escaping.** A backslash makes the next character plain text: `\|`, `\&`, `\(`, `\)`, `\,`, `\!` and `\ ` (an escaped space) are searched for literally, and `\\` is one backslash. For example `a\ b` finds the text `a b`, `\!x` finds `!x`, `a\|b` finds `a|b`. A `!` in the middle of a word (`a!b`) is already plain.

**Typing is forgiving.** A missing `)` is closed at the end and stray operators are ignored, so a half-typed query never errors. A query with nothing usable matches everything. In the filter dialog each field has its own query, and the fields are ANDed together; `R` clears them all.

**Paging.** Search covers the pages loaded so far (the footer says when more exist, and opening search loads more). Filters narrow the list on the server first, so they reach beyond what is loaded.

## Demo mode

`cloudssh --demo`:

Runs on built-in sample data (three realistic accounts: EC2, Auto Scaling, VPC, ECS, EKS, profiles to switch between, enough machines to page through). No cloud account or network is used, and SSH opens a harmless local shell that shows the command it would have run. The demo has 100+ machines and pages by 25, so background loading, `n` and the search limits are all easy to see; `--page-size 5` makes it more obvious.
