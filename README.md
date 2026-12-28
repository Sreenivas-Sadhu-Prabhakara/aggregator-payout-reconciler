# Aggregator payout reconciler

**Food-aggregator payout reconciler for restaurants and cloud kitchens.** A single Go binary, with no dependencies, that reconciles a delivery platform's settlement statement against your own order book — and then shows you what each dish really earns once commission comes out.

Part of **Open MSME**: free tools for micro and small businesses in India and the Philippines. [All tools](https://sreenivas-sadhu-prabhakara.github.io/openmsme/)

## What it does

A delivery aggregator settles one lump sum after deducting commission, a payment-gateway fee, packaging and tax across hundreds of orders. You know the total that reached your bank. You cannot tell whether it is right.

Give this tool two CSV files — your order export and the platform's settlement statement — and it:

- matches them order by order and computes what each order **should** have paid from the terms in your agreement;
- sorts every order into **settled correctly** (within a tolerance you set), **short-paid**, **over-paid**, or **in your books but never settled**;
- flags **commission overcharges**, where the commission charged implies a higher rate than your contract allows, and reports the rupee impact on each order;
- lists **settlement lines with no matching order** in your books, which usually means your own records are incomplete;
- computes the **true margin on every dish** after commission, packaging and withholding, sorted worst-first, flagging dishes that look profitable on the menu card and lose money on every order;
- shows one headline figure, **total money owed back**;
- exports each category as a CSV, plus a **dispute list** with the arithmetic shown line by line.

It also reports every row it could not read, with the line number and the offending cell. Nothing is dropped quietly.

**It does not send anything to anyone.** The dispute list is a file for you to check and send yourself.

## Who it's for

Restaurants and cloud kitchens selling through delivery aggregators, in India and the Philippines. A single outlet checking one month, or a small group reconciling several outlets one statement at a time. No accounting software needed: two CSV exports and the commission rate from your contract are enough.

## The regulation it implements

Two Indian withholding provisions and one Philippine one apply to money a delivery platform collects on your behalf, plus the GST a platform adds to its own fees. Each is a **named constant in one file** (`internal/payout/rates.go`) with its source and effective date, and each is **editable in the tool**. Because the rates changed during 2024, the tool offers one rate set per period: pick the one for the period you are reconciling. Checked 29 December 2026.

| Provision | Rate used | In force | Source |
|---|---|---|---|
| **GST TCS, section 52, CGST Act, 2017** | `GSTTCSSection52Notified` = **0.50%** (0.25% CGST + 0.25% SGST/UTGST, or 0.5% IGST) | from 10 July 2024 | Notification 15/2024-Central Tax and the matching integrated-tax notification, https://cbic-gst.gov.in/ (CBIC notifications) |
| | `GSTTCSSection52UntilJul2024` = **1.00%** | 1 October 2018 to 9 July 2024 | The rate notified when section 52 came into force on 1 October 2018; also the statutory ceiling `GSTTCSSection52Ceiling` ("not exceeding one per cent") |
| **TDS by the e-commerce operator**: s.194-O, Income-tax Act 1961 (earlier of credit or payment up to 31 March 2026; certificate Form 16A); s.393(1) Table Sl. No. 8(v), Income-tax Act 2025, payment code 1035 (from 1 April 2026; certificate Form 131) | `TDSSection194O` = **0.10%** of the gross amount of sales | from 1 October 2024 | https://egazette.gov.in/WriteReadData/2025/265620.pdf (s.393(1) Sl. 8(v); s.393(4) Sl. 11); https://help.tallysolutions.com/tds-nature-of-payment-income-tax-act/ (code 1035) |
| | `TDSSection194OUntilSep2024` = **1.00%** | 1 October 2020 to 30 September 2024 | Section 194-O as inserted by the Finance Act 2020; reduced by the Finance (No. 2) Act 2024 |
| No PAN | 5% (not a preset; enter it) | s.206AA up to 31 March 2026; s.397(2) from 1 April 2026 | https://egazette.gov.in/WriteReadData/2025/265620.pdf |
| Small individual/HUF seller | nil: gross sales through that platform in the year within Rs 5,00,000, PAN or Aadhaar given (set TDS to 0) | both Acts | s.194-O(4); s.393(4) Table Sl. No. 11, same gazette |
| **GST on the platform's own fees** (commission and gateway fee) | `GSTOnPlatformFeesIndia` = **18%**, deducted from the payout; not a withholding, and no credit for a s.9(5) restaurant. Set it to 0 if your statement's commission already includes it | the standard GST rate on these services | https://www.incorpx.io/blog/swiggy-zomato-payout-reconciliation-restaurant-books (a vendor's guide, not an official source: check your own statement) |
| **Philippines: withholding by e-marketplaces**, BIR RR 16-2023 as amended by RR 5-2025 | `PHEPlatformWithholding` = **0.50%** (1% of one-half of the gross remittance) on the order value less the platform's commission | from 11 January 2024 | https://kpmg.com/ph/en/insights/2024/01/special-intax-january-2024-issue-1-volume-1.html (9 January 2024); https://www.forvismazars.com/ph/en/insights/tax-alerts/bir-rmc-8-2024 (26 February 2024) |
| | nil while the seller's gross remittances from all platforms in the year stay within **PHP 500,000** (`PHEPlatformThresholdCentavos`) and the BIR-received sworn declaration has been lodged; nil for any period before 2024 | from 11 January 2024 | same sources |

**Settings saved by an earlier version.** Earlier versions offered a set called "India (TCS 1.00% + TDS 0.10%)", which used 1.00% TCS for every period, and a Philippine set that assumed nothing is withheld. A data file saved with either keeps its figures exactly as saved, so earlier results do not change. The page then says which saved figure is out of date and since when (1.00% TCS since 10 July 2024; the Philippine nil set since 11 January 2024), and offers the current figure as one button that also saves. A file saved before the GST-on-fees line existed is told the same way, and keeps expecting no fee tax until you take it.

**The carve-out that matters most to a restaurant.** Restaurant service supplied through an e-commerce operator was notified under **section 9(5)** of the CGST Act by Notification 17/2021-Central Tax (Rate), with effect from **1 January 2022**. The operator pays that GST itself, and **CBIC Circular 167/23/2021-GST** states that the operator is therefore not required to collect TCS under section 52 on it. So for cooked-food orders the expected GST TCS is **nil** — which is what the tool's default rate set (`RatesIndiaRestaurant`) assumes. TCS does still apply to anything you sell through the platform that section 9(5) does not cover. TDS by the platform applies either way.

**For the Philippines** the tool offers two sets: `RatesPhilippines` at 0.5% for a seller above PHP 500,000 a year (or without the sworn declaration), and `RatesPhilippinesNil` for a seller within the limit, or a period before 2024. The tool cannot see your other platforms, so it does not apply the PHP 500,000 limit itself, and it cannot model the year in which you cross it (tax is then taken on the part above the limit and on every later remittance): reconcile that month by hand. You claim what was withheld with BIR Form 2307. Whether a food-delivery platform counts as an e-marketplace under RR 16-2023 was not checked against the regulation's own definition; the sources read do not name food delivery.

Rates change. Confirm the figures in force for the period you are reconciling with the authority or your accountant — the tool lets you override every one.

## How the expected payout is defined

```
expected payout = gross value
                - restaurant-funded discount
                - commission  (agreed % x commissionable base)
                - payment-gateway fee
                - GST/VAT on fees (fee tax % x (commission + gateway fee))
                - packaging   (only if the restaurant bears it)
                - tax withheld (GST TCS + TDS on the base,
                                PH RR 16-2023 on the base less commission)

commissionable base = gross value - restaurant-funded discount
```

The commissionable base is defined in exactly one place (`CommissionableBase` in `internal/payout/order.go`) and used by every rule. Three decisions are built into it:

- The **platform-funded discount is not deducted.** When the platform buys a promotion for the customer, you sold at full price and commission belongs on full price. A statement that charges commission on the pre-discount value while paying out on the post-discount value is the commonest way a payout goes wrong.
- The **restaurant-funded discount is deducted.** That money was never earned.
- **Packaging, taxes and the delivery fee are outside the base.** They are not your sale.

The two Indian withholding rates are applied to that same base. That is a documented simplification: section 52 speaks of the net value of taxable supplies and the TDS provision of the gross amount of sales. The Philippine withholding is applied to that base less commission, because RR 16-2023 leaves the platform's own fee out. It does not take VAT out of a VAT-registered seller's menu price, so for such a seller the expected withholding is about 0.05% of the order too high (more than the Rs/PHP 1 tolerance only on orders above about 1,900).

A commission overcharge is reported separately but is **not added** to the money owed back. Because the expected payout already uses your agreed rate, every rupee of excess commission is already inside the short payment; adding it again would overstate the claim.

## Install and run

```sh
git clone https://github.com/sreenivas-sadhu-prabhakara/aggregator-payout-reconciler.git
cd aggregator-payout-reconciler

go run .                                      # run it straight away
go build -o aggregator-payout-reconciler .    # or keep the single binary
./aggregator-payout-reconciler
```

Then open **http://127.0.0.1:8080/**. Press `Ctrl-C` to stop.

| Flag | Default | Meaning |
|---|---|---|
| `-addr` | `127.0.0.1:8080` | Address to listen on. Keep it on the loopback interface. |
| `-data` | `./aggregator-payout-reconciler-data.json` | Where to keep imported statements and settings. |

There is a worked example built in — click **Load a worked example** to see the whole thing work before importing your own files. Its figures are illustrative, not real trading data.

### The files it reads

**Order export.** Needs an order reference, and either a gross value column or item columns. One row per order, or one row per dish line with the reference repeated — the shape is detected from the header. Optional: date, restaurant-funded discount, platform-funded discount, packaging charge, item name, quantity, unit price.

**Settlement statement.** Needs an order reference and a net settled (or payout) column. Optional: commission, payment-gateway fee, and withholding as either one combined column or separate TCS and TDS columns, which are summed.

**Food costs (optional).** Two columns: dish name, and the food cost of one unit. This is what turns on the per-dish margin table.

Column names are matched however the export spelled them — case, spaces, underscores, hyphens, hash markers, currency signs and suffixes, a byte-order mark. Deductions are read as deductions whether the statement signs them positive, negative or in accounting brackets. Ragged rows, stray quotes and Windows line endings are tolerated. Anything genuinely unreadable is reported with its line number rather than skipped in silence.

## Where your data is stored

One JSON file on your own machine: `./aggregator-payout-reconciler-data.json`, or wherever `-data` points. It holds the orders and settlement lines you imported, the food costs you entered and your contract terms. It is written with owner-only permissions, and written atomically (temporary file plus rename) so an interrupted save never truncates good data. Read it, edit it, back it up or delete it as you like.

**Nothing leaves the machine.** No outbound network calls of any kind: no telemetry, no analytics, no external fonts or scripts, no update check. It binds to `127.0.0.1` only, so it is not reachable from your network, and it refuses any request that did not come from its own page. It cannot contact the delivery platform and does not try.

## Scope and accuracy

This tool does arithmetic on two files you supply, against contract terms you enter. Read that sentence literally, because it bounds everything:

- It is **not tax advice**. It does not read your agreement and cannot know a term you have not told it. If your contract defines the commissionable base differently from the definition above, the effective-commission figures will differ from your contract by exactly that difference.
- It cannot tell a **genuine deduction from a wrong one**. A variance is a question to ask the platform, not proof of anything. Check a claim yourself before sending it.
- **Statutory rates change.** Every rate is dated and sourced above and overridable in the tool, but confirming the rate in force for your period is your call, not the tool's.
- Per-dish margins are only as good as the **food cost you enter**. A dish with no cost entered is shown with its margins measured against zero, and labelled as an upper bound rather than an answer.
- Packaging is attributed to a dish **pro rata by menu value**, because that is the only split that does not require you to tell the tool which dishes needed a container.
- Where one order was settled over **several statement rows**, those rows are summed, because that is what the bank received. Where your books record the same reference **twice**, the first is reconciled and the duplicate is reported rather than merged.

## Development

```sh
gofmt -l .              # must print nothing
go vet ./...
go test ./... -count=1
go build -o /tmp/aggregator-payout-reconciler-bin .
```

Every rule lives in `internal/payout` as a pure function with table-driven tests, so the arithmetic is testable without HTTP. The standard library is the only dependency; `go.mod` has no `require` block.

MIT licensed.
