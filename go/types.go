package tec

type Bracket struct {
	ToKWh   *float64 `json:"to_kwh"`
	RateTHB float64  `json:"rate_thb_per_kwh"`
}

type TOURates struct {
	Peak    float64 `json:"peak_thb_per_kwh"`
	OffPeak float64 `json:"off_peak_thb_per_kwh"`
	Holiday float64 `json:"holiday_thb_per_kwh"`
}

type Tariff struct {
	NameEN         string    `json:"name_en"`
	NameTH         string    `json:"name_th"`
	Category       string    `json:"category"`
	Metering       string    `json:"metering"`
	VoltageClass   string    `json:"voltage_class"`
	ServiceCharge  float64   `json:"service_charge_thb_per_month"`
	EnergyBrackets []Bracket `json:"energy_brackets,omitempty"`
	TOURates       *TOURates `json:"tou_rates,omitempty"`
}

type TOUSchedule struct {
	Timezone         string `json:"timezone"`
	Peak             struct {
		Weekdays      []int `json:"weekdays"`
		HourStart     int   `json:"hour_start"`
		HourEndExclus int   `json:"hour_end_exclusive"`
	} `json:"peak"`
}

type Result struct {
	Utility        string  `json:"utility"`
	TariffID       string  `json:"tariff_id"`
	YearBE         int     `json:"year_be"`
	Month          int     `json:"month"`
	UnitsKWh       float64 `json:"units_kwh"`
	EnergyCharge   float64 `json:"energy_charge_thb"`
	ServiceCharge  float64 `json:"service_charge_thb"`
	FTCharge       float64 `json:"ft_charge_thb"`
	Base           float64 `json:"base_thb"`
	SubtotalPreVAT float64 `json:"subtotal_pre_vat_thb"`
	VAT            float64 `json:"vat_thb"`
	Total          float64 `json:"total_thb"`
	TotalRounded   float64 `json:"total_rounded_thb"`
}
