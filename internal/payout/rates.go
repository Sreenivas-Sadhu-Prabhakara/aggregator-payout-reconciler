package payout

// ---------------------------------------------------------------------------
// Statutory rates. This is the ONE place in the tool where a rate set by law is
// written down, each with its source and the date it took effect. Everything
// else refers to these names, and every one of them can be overridden by the
// user, because notified rates change. Checked against the sources named here
// on 29 December 2026.
// ---------------------------------------------------------------------------

const (
	// GSTTCSSection52Ceiling is the ceiling the statute itself sets: section
	// 52(1) of the Central Goods and Services Tax Act, 2017 allows an
	// e-commerce operator to be required to collect tax at source at a rate
	// "not exceeding one per cent" of the net value of taxable supplies made
	// through it. It is not the rate in force today: see the next two.
	GSTTCSSection52Ceiling BasisPoints = 100 // 1.00%

	// GSTTCSSection52UntilJul2024 is the combined rate notified from
	// 1 October 2018 until 9 July 2024: 0.5% CGST + 0.5% SGST/UTGST, or 1%
	// IGST. Kept so that a settlement period before 10 July 2024 reconciles.
	GSTTCSSection52UntilJul2024 BasisPoints = 100 // 1.00%

	// GSTTCSSection52Notified is the combined rate in force from 10 July 2024
	// (Notification 15/2024-Central Tax and the matching integrated-tax
	// notification): 0.25% CGST + 0.25% SGST/UTGST for an intra-state supply,
	// or 0.5% IGST for an inter-state one.
	GSTTCSSection52Notified BasisPoints = 50 // 0.50%

	// TDSSection194O is the rate at which an e-commerce operator deducts
	// income tax from the gross amount of sales it facilitates for a
	// participant who has given a PAN, from 1 October 2024. The provision is
	// named by the date of the earlier of credit or payment:
	//   - up to 31 March 2026: section 194-O of the Income-tax Act, 1961
	//     (no PAN: section 206AA; certificate Form 16A);
	//   - from 1 April 2026: section 393(1), Table Sl. No. 8(v) of the
	//     Income-tax Act, 2025, payment code 1035 (no PAN: 5% under section
	//     397(2); certificate Form 131). The rate was carried over unchanged.
	// An individual or HUF seller whose gross sales through the operator in the
	// year do not exceed Rs 5,00,000 and who has given PAN or Aadhaar suffers
	// no deduction (old s.194-O(4); new s.393(4), Table Sl. No. 11).
	TDSSection194O BasisPoints = 10 // 0.10%

	// TDSSection194OUntilSep2024 is the section 194-O rate from 1 October 2020
	// (when the section began) up to 30 September 2024, kept so that an older
	// settlement period reconciles.
	TDSSection194OUntilSep2024 BasisPoints = 100 // 1.00%

	// PHEPlatformWithholding is the creditable withholding an e-marketplace
	// operator or digital financial services provider takes from what it
	// remits to a Philippine online seller: 1% of one-half of the gross
	// remittance, i.e. 0.5% of it, under BIR Revenue Regulations 16-2023
	// (in effect from 11 January 2024), as amended by RR 5-2025. The base is
	// what the buyer paid less returns and discounts, separately billed
	// delivery fees, VAT and the platform's own fee. Nothing is withheld while
	// the seller's gross remittances from all platforms in the year stay at
	// or below PHPEPlatformThresholdCentavos and the seller has lodged the
	// BIR-received sworn declaration; the seller credits the tax with BIR Form
	// 2307. Sources: KPMG Philippines Special InTax, January 2024; Forvis
	// Mazars on RMC 8-2024, 26 February 2024.
	PHEPlatformWithholding BasisPoints = 50 // 0.50%

	// PHEPlatformThresholdCentavos is the yearly gross remittance from all
	// platforms at or below which nothing is withheld: PHP 500,000. The tool
	// cannot see your other platforms, so it does not apply this itself; you
	// pick the rate set that fits.
	PHEPlatformThresholdCentavos int64 = 500_000_00

	// GSTOnPlatformFeesIndia is the GST an Indian platform adds to its own
	// commission and payment-gateway fee and deducts from the payout: the
	// standard 18% on services. It is not a withholding, and a restaurant
	// paying tax under section 9(5) cannot take credit for it. Check your
	// statement: if its commission column already includes the GST, set this
	// to zero.
	GSTOnPlatformFeesIndia BasisPoints = 1800 // 18.00%
)

const (
	// DefaultTolerancePaise is how far a settlement may differ from the
	// expected payout and still count as paid correctly: Rs 1.00. Aggregator
	// statements round in several places, so a rupee of noise per order is
	// not a dispute.
	DefaultTolerancePaise int64 = 100

	// DefaultCommissionTolerance is how far the effective commission rate may
	// exceed the agreed rate before it is called an overcharge: 0.01
	// percentage points, which is pure rounding.
	DefaultCommissionTolerance BasisPoints = 1
)

// RateSet is every rate and contract option needed to turn one order in the
// books into the payout that should have landed in the bank.
//
// Zero is a legitimate value for any rate. A rate set with both withholding
// rates at zero simply means "do not expect anything to be withheld", which
// is the correct setting in several real cases documented below.
type RateSet struct {
	// Name is shown in the UI and written into exports so that a dispute
	// letter says which assumptions produced the numbers.
	Name string

	// GSTTCS is tax collected at source by the operator, section 52 CGST.
	GSTTCS BasisPoints

	// TDS194O is income tax deducted by the operator: section 194-O of the
	// 1961 Act up to 31 March 2026, section 393(1) Sl. No. 8(v) of the 2025
	// Act from 1 April 2026. Applied to WithholdingBase.
	TDS194O BasisPoints

	// PlatformWHT is the Philippine withholding by an e-marketplace under
	// RR 16-2023. Unlike the two Indian rates it is applied to
	// PlatformWHTBase, which leaves out the platform's own commission.
	PlatformWHT BasisPoints

	// FeeTax is the GST or VAT the platform adds to its commission and
	// gateway fee and deducts from the payout.
	FeeTax BasisPoints

	// PGFee is the agreed payment-gateway or payment-mechanism fee, as a
	// share of the amount the customer actually paid. Leave it at zero if
	// your contract has no such fee, or if you would rather accept whatever
	// the operator charged than audit it (see Options.AuditPGFee).
	PGFee BasisPoints

	// PackagingBorneByRestaurant records who pays for packaging. When true,
	// the packaging charge on the order is a cost the restaurant carries and
	// is deducted from the expected payout. When false the operator collects
	// it from the customer and keeps it, so it neither adds to nor subtracts
	// from the restaurant's payout.
	PackagingBorneByRestaurant bool
}

// RatesIndia is the set for goods and anything else sold through an Indian
// platform that section 9(5) does not cover, from 1 October 2024: GST TCS at
// the 0.50% notified from 10 July 2024 and TDS at 0.10%. For earlier periods
// see RatesIndiaJul2024 and RatesIndiaUntilJul2024.
//
// Read RatesIndiaRestaurant before using this for a pure restaurant business.
func RatesIndia() RateSet {
	return RateSet{
		Name:                       "India goods and other sales, from 1 Oct 2024 (TCS 0.50% + TDS 0.10%)",
		GSTTCS:                     GSTTCSSection52Notified,
		TDS194O:                    TDSSection194O,
		FeeTax:                     GSTOnPlatformFeesIndia,
		PackagingBorneByRestaurant: true,
	}
}

// RatesIndiaJul2024 is the same sales for a period from 10 July to
// 30 September 2024: TCS already at 0.50%, TDS still at 1.00%.
func RatesIndiaJul2024() RateSet {
	return RateSet{
		Name:                       "India goods and other sales, 10 Jul to 30 Sep 2024 (TCS 0.50% + TDS 1.00%)",
		GSTTCS:                     GSTTCSSection52Notified,
		TDS194O:                    TDSSection194OUntilSep2024,
		FeeTax:                     GSTOnPlatformFeesIndia,
		PackagingBorneByRestaurant: true,
	}
}

// RatesIndiaUntilJul2024 is the same sales for a period from 1 October 2020
// to 9 July 2024: TCS 1.00% and TDS 1.00%.
func RatesIndiaUntilJul2024() RateSet {
	return RateSet{
		Name:                       "India goods and other sales, 1 Oct 2020 to 9 Jul 2024 (TCS 1.00% + TDS 1.00%)",
		GSTTCS:                     GSTTCSSection52UntilJul2024,
		TDS194O:                    TDSSection194OUntilSep2024,
		FeeTax:                     GSTOnPlatformFeesIndia,
		PackagingBorneByRestaurant: true,
	}
}

// RatesIndiaRestaurant is the set that fits most restaurants and cloud
// kitchens selling cooked food through a delivery platform.
//
// Restaurant service supplied through an e-commerce operator was notified
// under section 9(5) of the CGST Act by Notification 17/2021-Central Tax
// (Rate) with effect from 1 January 2022. The operator pays the GST on that
// supply itself, and CBIC Circular 167/23/2021-GST states that the operator is
// therefore not required to collect tax at source under section 52 on it. So
// for cooked-food orders the expected GST TCS is nil — but TDS still applies,
// and TCS does still apply to anything you sell through the platform that is
// not covered by section 9(5), such as goods, or restaurant service at
// "specified premises".
//
// If your settlement statement does show a TCS line against cooked food, that
// is itself worth asking the operator about.
func RatesIndiaRestaurant() RateSet {
	return RateSet{
		Name:                       "India restaurant service, s.9(5) (TCS nil + TDS 0.10%)",
		GSTTCS:                     0,
		TDS194O:                    TDSSection194O,
		FeeTax:                     GSTOnPlatformFeesIndia,
		PackagingBorneByRestaurant: true,
	}
}

// RatesIndiaRestaurantUntilSep2024 is the restaurant set for a period from
// 1 January 2022 to 30 September 2024, when TDS was 1.00%.
func RatesIndiaRestaurantUntilSep2024() RateSet {
	return RateSet{
		Name:                       "India restaurant service, s.9(5), 1 Jan 2022 to 30 Sep 2024 (TCS nil + TDS 1.00%)",
		GSTTCS:                     0,
		TDS194O:                    TDSSection194OUntilSep2024,
		FeeTax:                     GSTOnPlatformFeesIndia,
		PackagingBorneByRestaurant: true,
	}
}

// RatesPhilippines is the set for a Philippine seller whose gross remittances
// from all platforms in the year are above PHP 500,000 (or who has not lodged
// the sworn declaration), from January 2024: 0.5% under RR 16-2023.
//
// The platform's VAT on its own commission is left at zero because whether a
// statement adds it separately varies; enter 12% if yours does.
func RatesPhilippines() RateSet {
	return RateSet{
		Name:                       "Philippines, above PHP 500,000 a year, from 2024 (withholding 0.50%, RR 16-2023)",
		PlatformWHT:                PHEPlatformWithholding,
		PackagingBorneByRestaurant: true,
	}
}

// RatesPhilippinesNil is the set for a Philippine seller within PHP 500,000 a
// year who has lodged the sworn declaration, or for any period before 2024.
func RatesPhilippinesNil() RateSet {
	return RateSet{
		Name:                       "Philippines, PHP 500,000 or less with sworn declaration, or before 2024 (nil)",
		PackagingBorneByRestaurant: true,
	}
}

// RatesNone switches withholding off entirely, for a platform that settles
// gross and leaves every tax to the restaurant.
func RatesNone() RateSet {
	return RateSet{Name: "No withholding", PackagingBorneByRestaurant: true}
}

// Presets lists the rate sets the UI offers, in the order it offers them.
func Presets() []RateSet {
	return []RateSet{
		RatesIndiaRestaurant(),
		RatesIndia(),
		RatesIndiaRestaurantUntilSep2024(),
		RatesIndiaJul2024(),
		RatesIndiaUntilJul2024(),
		RatesPhilippines(),
		RatesPhilippinesNil(),
		RatesNone(),
	}
}

// Names of rate sets earlier versions of the tool offered. A data file saved
// under one of them carries a figure that was wrong when saved; see the
// stale-settings check in main.go.
const (
	OldPresetIndia       = "India (TCS 1.00% + TDS 0.10%)"
	OldPresetPhilippines = "Philippines (no withholding assumed — enter your own rate)"
)

// Options parameterise one reconciliation run.
type Options struct {
	// Aggregator is the platform these statements came from, written into
	// exports so a dispute names the right counterparty.
	Aggregator string

	// AgreedCommissionPct is the commission rate in the restaurant's
	// agreement with the platform, in basis points.
	AgreedCommissionPct BasisPoints

	// Rates holds the withholding and fee rates. See RateSet.
	Rates RateSet

	// TolerancePaise is the per-order rounding allowance. Zero means use
	// DefaultTolerancePaise.
	TolerancePaise int64

	// CommissionTolerance is the allowance on the effective commission rate.
	// Zero means use DefaultCommissionTolerance.
	CommissionTolerance BasisPoints

	// AuditPGFee decides whether the payment-gateway fee is checked against
	// Rates.PGFee (true) or simply accepted as charged (false). It is false
	// by default so that a restaurant with no agreed gateway rate does not
	// see every single order reported as short-paid.
	AuditPGFee bool
}

// Tolerance returns the per-order rounding allowance actually in force.
func (o Options) Tolerance() int64 {
	if o.TolerancePaise <= 0 {
		return DefaultTolerancePaise
	}
	return o.TolerancePaise
}

// CommissionTol returns the commission-rate allowance actually in force.
func (o Options) CommissionTol() BasisPoints {
	if o.CommissionTolerance <= 0 {
		return DefaultCommissionTolerance
	}
	return o.CommissionTolerance
}
