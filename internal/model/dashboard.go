package model

// DashboardData is the JSON shape returned to the frontend
type DashboardData struct {
	TotalTours       int       `json:"totalTours"`
	UpcomingTours    int       `json:"upcomingTours"`
	TotalBookings    int       `json:"totalBookings"`
	PaymentsReceived float64   `json:"paymentsReceived"`
	MonthlyBookings  []int     `json:"monthlyBookings"`
	MonthlyPayments  []float64 `json:"monthlyPayments"`
}
