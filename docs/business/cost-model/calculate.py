"""Offline planning model. No APIs, credentials, network calls or vendor purchases.

Run: python docs/business/cost-model/calculate.py
Edit assumptions.json or override a scenario with command-line flags.
"""

import argparse
import json
from decimal import Decimal, ROUND_CEILING
from pathlib import Path

D = lambda value: Decimal(str(value))


def money(value):
    return f"{'-' if value < 0 else ''}${abs(value):.2f}"


def ceil_int(value):
    return int(value.to_integral_value(rounding=ROUND_CEILING))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--paying-accounts", type=int, default=100)
    parser.add_argument("--free-ratio", type=Decimal)
    parser.add_argument("--report-cost", type=Decimal)
    parser.add_argument("--hourly-labor", type=Decimal)
    parser.add_argument("--research-hours", type=Decimal)
    args = parser.parse_args()
    config = json.loads(Path(__file__).with_name("assumptions.json").read_text(encoding="utf-8"), parse_float=Decimal)
    if args.paying_accounts <= 0:
        parser.error("--paying-accounts must be positive")
    for field in ("free_ratio", "report_cost", "hourly_labor", "research_hours"):
        value = getattr(args, field)
        if value is not None and value < 0:
            parser.error(f"--{field.replace('_', '-')} cannot be negative")

    n = D(args.paying_accounts)
    ratio = args.free_ratio if args.free_ratio is not None else D(config["free_to_paid_ratio"])
    report = args.report_cost if args.report_cost is not None else D(config["budgeted_assessment_cost"])
    wage = args.hourly_labor if args.hourly_labor is not None else D(config["labor_hourly_value"])
    hours = args.research_hours if args.research_hours is not None else D(config["editorial_hours_monthly"])
    fixed_cash = sum((D(v) for v in config["fixed_cash_monthly"].values()), D(0))
    editorial = hours * wage
    free_burden = ratio * D(config["active_free_cost_reserve"])

    def cost(plan, reports, accounts=n, scan_cost=D(0)):
        price = D(plan["price"])
        fee = price * D(config["payment_percentage"]) + D(config["payment_fixed"])
        reserve = price * D(config["refund_reserve_percentage"])
        direct_cash = fee + reserve + D(plan["account_service_reserve"]) + D(reports) * report + D(plan.get("market_scans", 0)) * scan_cost
        support = D(plan["support_minutes"]) / 60 * wage
        cash_loaded = direct_cash + free_burden + fixed_cash / accounts
        total = cash_loaded + support + editorial / accounts
        return {"direct_cash": direct_cash, "support": support, "cash_loaded": cash_loaded, "total": total, "margin": (price-total)/price*100}

    print("# Calculated cost tables\n")
    print(f"Assumptions as of {config['as_of']}; modeled estimates, not measured invoices. USD per paying workspace/month.\n")
    print(f"Scenario: {int(n)} paying workspaces; {ratio} active Free per paid; {money(report)} per assessment; {money(wage)}/hour labor; {hours} editorial hours/month.\n")
    print("## Assessment token budget\n")
    print("| Stage | Input cost | Billed output cost | Total |")
    print("| --- | ---: | ---: | ---: |")
    input_total = output_total = D(0)
    for stage in config["assessment_stages"]:
        rates = config["model_rates_per_million"][stage["model"]]
        input_cost = D(stage["input_tokens"]) * D(rates["input"]) / 1000000
        output_cost = D(stage["billed_output_tokens"]) * D(rates["output"]) / 1000000
        input_total += input_cost
        output_total += output_cost
        print(f"| {stage['name']} | ${input_cost:.5f} | ${output_cost:.5f} | ${input_cost+output_cost:.5f} |")
    ai = (input_total * (1 + D(config["cache_write_input_uplift"])) + output_total) * (1 + D(config["retry_contingency_fraction"])) * (1 + D(config["regional_uplift"]))
    embedding = D(config["embedding_tokens"]) * D(config["embedding_rate_per_million"]) / 1000000
    calculated = ai + embedding + D(config["assessment_compute_retrieval_allowance"])
    print(f"\nAI after cache-write, retry and regional allowances: ${ai:.5f}. With embeddings and compute/retrieval: ${calculated:.5f}; conservative all-in assessment budget: {money(report)}.\n")
    print("Output token counts include reasoning tokens. No cache-hit, Batch, or Flex saving is assumed.\n")
    if report < calculated:
        print("WARNING: chosen assessment budget is below the modeled pipeline cost.\n")

    print("## Revised candidate plans at full allowance\n")
    print("| Plan | Price | Assessments | Direct cash cost | Cost incl. free burden, fixed costs and operating labor | Remaining | Operating margin |")
    print("| --- | ---: | ---: | ---: | ---: | ---: | ---: |")
    for plan in config["plans"]:
        if not plan["price"]:
            continue
        c = cost(plan, plan["assessments_full"])
        print(f"| {plan['name']} | {money(D(plan['price']))} | {plan['assessments_full']} | {money(c['direct_cash'])} | {money(c['total'])} | {money(D(plan['price'])-c['total'])} | {c['margin']:.1f}% |")

    print("\n## Required price for target operating margin, revised full allowances\n")
    print("| Plan | Price at 60% margin | Price at 70% margin |")
    print("| --- | ---: | ---: |")
    proportional = D(config["payment_percentage"]) + D(config["refund_reserve_percentage"])
    for plan in config["plans"]:
        if not plan["price"]:
            continue
        c = cost(plan, plan["assessments_full"])
        non_price_cost = c["total"] - D(plan["price"]) * proportional
        floor60 = non_price_cost / (1 - proportional - D('.60'))
        floor70 = non_price_cost / (1 - proportional - D('.70'))
        print(f"| {plan['name']} | {money(floor60)} | {money(floor70)} |")

    founder = next(p for p in config["plans"] if p["name"] == "Founder")
    print("\n## Founder by scale, typical 2 assessments/month\n")
    print("| Paying accounts | Active Free | Cash operating cost/paid account | With editorial/support labor | Remaining/paid account |")
    print("| --- | ---: | ---: | ---: | ---: |")
    for size in (5, 20, 50, 100, 200):
        c = cost(founder, founder["assessments_typical"], accounts=D(size))
        print(f"| {size} | {D(size)*ratio:g} | {money(c['cash_loaded'])} | {money(c['total'])} | {money(D(founder['price'])-c['total'])} |")

    print("\n## Original brief at full allowance, scan cost sensitivity\n")
    print("| Plan | Price | Total cost if scan costs $3 | Total cost if scan costs $10 |")
    print("| --- | ---: | ---: | ---: |")
    for plan in config["original_brief_plans"]:
        low = cost(plan, plan["assessments_full"], scan_cost=D(3))
        high = cost(plan, plan["assessments_full"], scan_cost=D(10))
        print(f"| {plan['name']} | {money(D(plan['price']))} | {money(low['total'])} | {money(high['total'])} |")

    print("\n## Founder full-allowance assessment sensitivity\n")
    print("| Cost per assessment | Total operating cost/account | Remaining/account |")
    print("| --- | ---: | ---: | ---: |")
    for sensitivity in (D('0.30'), D('1.00'), D('3.00')):
        old_report = report
        report = sensitivity
        c = cost(founder, founder["assessments_full"])
        report = old_report
        print(f"| {money(sensitivity)} | {money(c['total'])} | {money(D(founder['price'])-c['total'])} |")

    typical = cost(founder, founder["assessments_typical"])
    contribution_cash = D(founder["price"]) - typical["direct_cash"] - free_burden
    contribution_labor = contribution_cash - typical["support"]
    print("\n## Operating break-even, typical Founder usage\n")
    if contribution_cash > 0:
        print(f"Cash-only break-even: {ceil_int(fixed_cash/contribution_cash)} paying accounts.")
    else:
        print("Cash-only break-even: unavailable; account contribution is nonpositive.")
    if contribution_labor > 0:
        print(f"Including modeled editorial/support labor: {ceil_int((fixed_cash+editorial)/contribution_labor)} paying accounts.")
        print(f"For another $1,000/month surplus after those costs: {ceil_int((fixed_cash+editorial+1000)/contribution_labor)} paying accounts.")
    else:
        print("Labor-inclusive break-even: unavailable; account contribution is nonpositive.")
    print("\nExcludes development/admin/sales labor, acquisition, incorporation, legal review, exceptional licenses, taxes, FX, payout charges and infrastructure step-ups. These are operating scenarios, not company-profit forecasts. Scan prices and reserve amounts are assumptions, not vendor quotations. The fixed budget must be re-priced when usage exceeds actual allowances.")


if __name__ == "__main__":
    main()
