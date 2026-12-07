<p align="center">
  <a href="https://whisk.run">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://github.com/whisk-hosting/cli/raw/main/.github/whisk-wordmark-light-ink.svg">
      <img alt="Whisk" src="https://github.com/whisk-hosting/cli/raw/main/.github/whisk-wordmark.svg" width="220">
    </picture>
  </a>
</p>

<h1 align="center">Shop</h1>

<p align="center">
  <strong>A business's website and online shop in one, with one admin, live on Whisk from one prompt.</strong>
</p>

<p align="center">
  <img alt="MIT licence" src="https://img.shields.io/badge/licence-MIT-14213d">
  <img alt="Whisk commerce engine" src="https://img.shields.io/badge/commerce-Whisk%20engine-14213d">
  <img alt="Whisk content engine" src="https://img.shields.io/badge/editor-Whisk%20content%20engine-14213d">
  <img alt="Go" src="https://img.shields.io/badge/pages-Go-14213d">
  <img alt="NZD and AUD with GST" src="https://img.shields.io/badge/sells%20in-NZD%20%7C%20AUD-e3a92b">
</p>

<p align="center">
  <a href="#put-it-live">Put it live</a> ·
  <a href="#what-you-get">What you get</a> ·
  <a href="#make-it-yours">Make it yours</a> ·
  <a href="#what-whisk-is">What Whisk is</a> ·
  <a href="#how-it-works">How it works</a>
</p>

<p align="center">
  <img alt="The shop's home page" src=".github/home.webp" width="900">
</p>

## Put it live

Give your coding agent (Claude Code, Codex, Cursor, Gemini CLI or any other) this prompt:

> Read https://whisk.run/skill and install the Whisk CLI. Then, in a new empty folder, run
> `whisk init --template shop` and `whisk deploy`, and give me the address the shop is live at
> and the address of its admin. If it needs more memory, tell me where to turn on Boost. Then walk
> me through its setup list (`whisk call GET /admin/whisk/setup`) one item at a time until it is
> taking orders, including signing up for Stripe if I want card payments.

Or run it yourself:

```sh
curl -fsSL https://github.com/Whisk-Hosting/cli/releases/latest/download/install.sh | sh     # Windows: irm https://github.com/Whisk-Hosting/cli/releases/latest/download/install.ps1 | iex
mkdir my-shop && cd my-shop
whisk login
whisk init --template shop
whisk deploy
```

The shop is live at `https://<app>--<business>.whisk.page`, selling in New Zealand dollars with
GST included. Open `/app` on it and sign in with your Whisk account to add products and pages.
It needs about 700 MB of memory: a paid Whisk plan with Boost on the app, or a Promoted app,
which an owner turns on from the app's page in the dashboard.

It opens for orders once it is set up ([Set it up](#set-it-up)): until then the site and the
cart work, and checkout says the shop isn't taking orders yet.

## Set it up

A shop that takes orders nobody hears of, or that customers can't pay or get delivered, lets
them down, so checkout stays closed until the business has given:

- **who is emailed each new order**, and **who is emailed each enquiry** from the website's forms
  (a customer who replies to an order email reaches that address too);
- **a way to be paid**: Stripe for cards, Apple Pay, Google Pay and Afterpay, Windcave, PayPal, or
  the bank account customers pay into by transfer ([Take payments](#take-payments));
- **delivery options and prices** for each country it sells in: none is assumed;
- **the business's name**, as it goes on tax invoices.

Its GST number, phone and address (shown on order confirmations, so they serve as tax invoices),
privacy, returns and terms pages, and its own domain and email address are recommended.

The setup card above the orders in the admin lists what is left and takes the business's details;
the Store page keeps them to change later, with no deploy. An agent reads the same list, each item
with step-by-step instructions to walk the person through (signing up for Stripe included), and
sends the details:

```sh
whisk call GET /admin/whisk/setup
whisk call POST /admin/whisk/setup --data '{"orders_email": "orders@example.co.nz", "enquiries_email": "hello@example.co.nz"}'
```

## What you get

<p align="center">
  <img alt="Editing the home page in the admin, with the live preview beside it" src=".github/editor.webp" width="900">
</p>

- **One admin for everything** at `/app`: orders, products, stock, customers, promotions and
  price lists beside Pages, Product pages, Menu and Media. The team signs in with their Whisk
  accounts, so there are no passwords to share.
- **A shop**: categories, collections, search, a cart, checkout, customer accounts with an
  emailed sign-in code or a password, order history, and order and password emails.
- **Payments**: cards, Apple Pay, Google Pay and Afterpay through Stripe, cards through
  Windcave, PayPal, and bank transfer, with payment taken when an order is placed or when it is
  sent.
- **New Zealand or Australia**: prices in NZD with 15% GST or AUD with 10% GST, included in
  prices or added at checkout, with a delivery zone for each country made on the first deploy.
- **A website around it**: pages built from blocks (hero, text, picture, columns, list, products,
  form, HTML) at any address, shared lists (testimonials, people, questions, locations, logos)
  edited once and shown on any page, and a story under each product's live price, options and stock.
- **A live preview** beside the editor that follows each change, drafts only the team can see,
  and every earlier version kept.
- **Forms** that save each entry in the shop's own database, behind a bot check.
- **Search engines covered**: one `sitemap.xml` and `robots.txt` for the shop and the website,
  page titles and descriptions, and old addresses sent to new ones in one hop.
- **Built for phones first**, with every page drawn on the server.
- **Hosting handled by Whisk**: HTTPS, your own domain, backups, logs, storage for product
  pictures, email, and a move to another server by itself if one fails.
- **Trade ordering** for businesses that sell to other businesses (companies, trade prices,
  approvals, pay on account) comes with a Promoted app.

<p align="center">
  <img alt="The products in the admin" src=".github/admin.webp" width="440">
  &nbsp;
  <img alt="A product on a phone" src=".github/phone.webp" width="240">
</p>

## Make it yours

The live shop is a plain, tidy start. Ask your agent for the rest, in the same folder:

> Restyle this shop for my business, Maple Street Coffee, a roastery in Portland. Use warm colors
> and a serif for headings, add our three coffees and a pour-over kit with their prices, and an "Our
> story" page, then deploy it.

> Take card payments with Stripe and tell me exactly where to paste each key.

> Point shop.example.com at this shop.

Anyone on the team changes products, prices, stock, words and pictures in the admin. The agent
can make the same changes for you through the admin's API at `/admin` on the shop's address,
with its Whisk credential (`whisk call POST /admin/stores/<id> --data '{"name": "…"}'`), as the
person it works for. The look and new kinds of blocks are changed in the code, by the agent.

## What Whisk is

[Whisk](https://whisk.run) is hosting for business apps and websites built by AI coding agents.
The agent installs the `whisk` CLI, describes the app in `whisk.yaml` and runs `whisk deploy`;
Whisk supplies sign-in, a Postgres database, backups, storage, email, scheduled jobs and
security, so the agent writes only the app. This shop is one of its starting points, with the
[website](https://github.com/whisk-hosting/site) and the starter apps in the
[CLI](https://github.com/whisk-hosting/cli).

## How it works

A business's website and online shop on Whisk, headless, in one app on one address. A small Go
server draws every page from two back ends beside it: Whisk's commerce engine for products, prices, stock,
carts, orders and payments, which answers [Medusa](https://medusajs.com)'s API and runs Medusa's
admin screens, and Whisk's content engine for the website's pages, each product's story, the
menus and the pictures, which answers [Payload](https://payloadcms.com)'s API at `/cms/api` and
runs the site editor at `/cms`. On Whisk's machines both engines answer the shop themselves; in
a preview or on a laptop they run beside its pages. It sells in New Zealand dollars with GST
included, or in Australia (`SHOP_COUNTRY`, below), or in both on two domains (`SHOP_MARKETS`), takes cards, Apple Pay, Google Pay and
Afterpay through Stripe, cards through Windcave, PayPal, and bank transfer, and emails customers
their orders. Customers sign in with an emailed code or a password. Any business can run it.
It needs about 700 MB of memory, which a Promoted app has; trade ordering (companies, trade
prices, approvals, pay on account) comes with any paid plan (`b2b: true`), or with a Promoted
app on the free plan.

The business's Whisk team runs everything from one admin at `/app` with their Whisk sign-in:
orders, products and customers, and beside them Pages, Product pages, Menu and Media, which open
the site editor inside the admin. A page is a list of blocks (hero, text, picture, columns, list,
products, form, HTML) at an address, a list block showing one of the shared lists, and rich text
holding pictures and callouts where they go, which an agent may send as HTML
(`{"html": "…"}`); drafts are seen only by the team, in a preview that follows
the edit. A product's page at `/products/<handle>` shows its live price, options and stock from
the engine, then the blocks of the product page with the same handle. A form block posts to
`/forms/<name>`, kept in the database's `form_entries` table. A coding agent edits the pages
through the API at `/cms/api` on the shop's address, with its Whisk credential
(`Authorization: Bearer $WHISK_TOKEN`), as the person it works for; each version of a page
records who made it, as "Claude for Jane Doe" for an agent's change.

The shop's pages are at `/products` (the product list; `/shop` is sent there), `/categories`,
`/collections`, `/cart`, `/checkout`, `/account`, `/order` and `/search`, each without a last
slash; every other address is the website's, with one `sitemap.xml` and `robots.txt` for both.
`/` is the website's page at `/`, or the product list until there is one. A product's `brand` in
its metadata names its brand to search engines (the shop's name otherwise). Old addresses go in `redirects.json` (`{"from": "/old", "to": "/new"}`, or
`"status": 410` for a page that is gone). Starting content goes in `content/` (`content/README.md` says how)
and is added once, never over an edit.

A page's title in search results is its own and the shop's name (`Gloves | Maple Street
Coffee`), or its own alone when both would pass 60 characters. A product page's Search fields
set its whole title, its description and, for the same product in another size, the product
search engines should list instead (its canonical address); without them the title is the
product's and the description its subtitle or details. The Menu's Shop in search tab, shown
only in a shop, sets the title and description of the product list at `/products` and of each
category by its handle. Without them a category uses its own description from the shop admin,
and a list is described by the first products in it, cut at a whole name to at most 155
characters (`Coffee at Maple Street Coffee: Ethiopia Guji, Colombia Huila and more.`).
`robots.txt` is the website's own lines (from a moved site, without its `Sitemap:` lines) and
then the shop's: crawlers stay out of `/cart`, `/checkout`, `/account` and what is under them
(a page such as `/checkout-guide` stays listed), `/order/`, `/app` and `/cms`, may read the
pictures Whisk serves at `/.whisk/` and the editor's at `/cms/api/media/file/`, and are given
the one `sitemap.xml`.

The look is `theme/`, plain HTML with Go's template tags: the frame (`theme/shop.html`), one file
per block (`theme/blocks/<block>.html`), the shop's
pages (`theme/pages/`), the pieces they share such as a product card or an order
(`theme/parts/`) and `theme/shop.css`, which goes inline in every page. A block's file reads the
block's fields as `.B.<field>`; a page reads what its handler gives it as `.Data`, and the shop,
the menus and the cart's count beside it. Add a block of the shop's own with two files of the
same name: its fields in `content/blocks/<slug>.json` (`{"label": "Pricing table", "fields":
[{"name": "heading", "type": "text", "label": "Heading"}]}`; the types are text, textarea, words,
picture, check, number, select, link, group and rows), which the editor builds its form from,
and its look in `theme/blocks/<slug>.html`. Files in
`public/` are served as they are. The server's own code (`*.go`) rarely needs a change; under
`npm run dev` a change to `theme/` shows on the next page.

```
main.go                     the server: the engine beside it, the editor, redirects, files, pages,
                            and the migrate step (the commerce engine's setup: NZD with GST, the
                            region, delivery, the storefront's key, where the app runs it)
editor.go                   the content engine beside the server off Whisk's machines, /cms to it
route.go                    what each request is, before the shop's pages (pure, table-tested)
pages.go, actions.go        each page and form of the shop, a function to an Answer
reads.go, store.go          the commerce engine's API
catalogue.go, seo.go        money, prices, carts, orders, addresses; titles, links, structured data
draw.go, render.go          drawing pages from theme/
theme/                      every page: the frame, the blocks, the shop's pages, the look
src/admin/                  Medusa's admin screens with Pages, Product pages, Menu and Media
content/                    starting content and the shop's own blocks
scripts/shop.mjs            build, shop, start, migrate, dev
```

## Run it on your computer

`whisk dev` needs Docker with the compose plugin, and the build needs Go (https://go.dev/dl) for
the pages' server. `whisk dev` starts Postgres, the cache and a local edge, then runs the shop with
the environment it has in production:

```
npm install
npm run build
whisk dev --as you@example.com --roles owner -- npm run start
```

These lines work the same in PowerShell, Command Prompt and a Unix shell. `whisk dev` runs the
migrate step (`server migrate` in the build) first. Open http://127.0.0.1:3000 for the shop and
http://127.0.0.1:3000/app for the admin. `npm run dev` instead runs the shop from its source.
`whisk dev` downloads Whisk's commerce and content engines for your computer and runs the shop
on them.

## Where it sells

New Zealand, in New Zealand dollars with 15% GST included in prices, unless `env` in
`whisk.yaml` says otherwise before the first deploy (setup adds the market's region, tax and
delivery once and then leaves them to the admin):

| Setting | Values |
|---|---|
| `SHOP_COUNTRY` | `nz` (default) or `au`: Australian dollars, 10% GST |
| `SHOP_PRICES_INCLUDE_TAX` | `false` when prices are entered before tax and the tax is added at checkout |
| `SHOP_TIME_ZONE` | the time zone order dates are shown in, such as `Australia/Perth` |

With prices before tax, the cart, checkout, order pages and emails show lines and the subtotal
before tax, the tax on its own line, then the total.

## Sell in several countries

One shop can sell in each market on its own domain. Add each domain to the app in the dashboard,
then list them in `env` instead of `SHOP_COUNTRY`:

```yaml
env:
  SHOP_MARKETS: "nz=example.co.nz, au=example.com.au"
```

Each domain then has its own currency, tax, delivery, stock and products, and the first market
listed answers every other address. Setup gives each market a sales channel, so a product is sold
in a market when it is in that market's channel; staff choose them in the admin. A shop that
already sells keeps its products in the market it sold in.

- `catalogue.json` products name where they are sold and their price in each:
  `"markets": ["au"]`, `"price": {"nz": 24, "au": 22}` (one number is the price everywhere).
- A website page can be for one site only (Only on, beside the page in the editor). That site
  shows it at its address instead of the page for every site, such as each country's delivery page.
- `SHOP_ORDERS_TO_AU`, `SHOP_EMAIL_FROM_AU`, `SHOP_TIME_ZONE_AU` and
  `SHOP_PRICES_INCLUDE_TAX_AU` set one market's own; without them the plain setting applies.
- Emails link to the customer's own site, and each site's sitemap lists what it sells.

## Hear of each order and enquiry

The addresses in the setup ([Set it up](#set-it-up)) are told of each new order (what was bought,
who by, how it was paid, and a link to the order in the admin) and each enquiry from the website's
forms, which is also kept in the editor. Replying to either answers the customer. `SHOP_ORDERS_TO`
in `env`, addresses separated by commas, adds more for orders, or one market's with
`SHOP_ORDERS_TO_AU`.

## The emails in the business's own look

`SHOP_EMAIL_LOGO` (an https address of the logo, about 240 by 48), `SHOP_EMAIL_BUTTON` and
`SHOP_EMAIL_HEADING` (`#rrggbb` colours) in whisk.yaml put the logo in place of the shop's name and
colour the buttons and headings of every email the shop sends: sign-in codes, password setup,
orders and trade invitations. A value that is neither is ignored. A preview holds email to anyone
outside the team; open it under Held email on the preview's Environments page, or with
`whisk email held`, to see it as sent.

## Start with a catalogue

`catalogue/catalogue.json` lists products to start with: `{"products": [{"handle":
"ethiopia-guji", "title": "Ethiopia Guji, 250 g", "price": 24, "sku": "ETH-250", "categories":
["Coffee"], "options": [{"title": "Grind", "values": ["Whole beans", "Ground"]}], "images":
["guji.jpg"]}]}`. Prices are entered as the market enters them (with or without tax);
`inStock: false` lists a product as sold out until staff add stock. A picture is a file in
`catalogue/images`, stored on Whisk, or an address (`/catalogue/guji.jpg` from
`public`, or `https://…`) used as it is. A job adds every product and category the
shop does not have yet, by handle, within a minute of each deploy, so products staff change in
the admin are never overwritten.

## Take payments

Bank transfer is on once the business's account is in the setup ([Set it up](#set-it-up)). Each
other way to pay is on when its secrets are
declared under `secrets` in `whisk.yaml` and a person sets their values in the dashboard (the
deploy waits until they have):

| Provider | Secrets |
|---|---|
| Stripe | `STRIPE_API_KEY`, `STRIPE_PUBLISHABLE_KEY`; the shop makes its own webhook. Add `STRIPE_TEST_API_KEY` and `STRIPE_TEST_PUBLISHABLE_KEY` for a test mode switch |
| Windcave | `WINDCAVE_USERNAME`, `WINDCAVE_API_KEY` |
| PayPal | `PAYPAL_CLIENT_ID`, `PAYPAL_CLIENT_SECRET` |

Stripe's webhook needs no setting: on start the shop makes its endpoint at
`https://<shop>/hooks/payment/stripe_stripe`, keeps its signing secret sealed in its own database,
follows the shop to a new address, and replaces any other endpoint at that address. A restricted
key needs Webhook Endpoints: Write as well as what payments need. To manage the endpoint yourself,
set `STRIPE_WEBHOOK_SECRET` (and `STRIPE_TEST_WEBHOOK_SECRET` for the test keys) and the shop
leaves Stripe's endpoints alone.

With test keys set too, the admin's Store page has a Stripe test mode switch. New payments use the
mode it is in, from the next payment on, with no deploy; a payment made in one mode is captured
and refunded in that mode after a switch, and an order paid in test mode is marked on its page.

`*_CAPTURE: manual` in `whisk.yaml` takes payment when an order is sent rather than when it is
placed; `WINDCAVE_ENVIRONMENT` and `PAYPAL_ENVIRONMENT` other than `live` use their test
systems.

## Test it

`npm test` runs the unit tests; `npm run typecheck` checks the types of the server and the pages,
and `cd cms && npm run typecheck` those of the editor.

## Ship it

`whisk doctor`, then `whisk deploy -m "<what changed, for the shop's customers and staff>"`.

## Licence

MIT. The photographs in the screenshots are from [Unsplash](https://unsplash.com), and Maple
Street Coffee is made up.
