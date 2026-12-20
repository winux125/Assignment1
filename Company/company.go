package company

import (
	"errors"
	"fmt"
	"sort"
)

type Employee interface{ GetDetails() string }

type FullTimeEmployee struct {
	Name          string
	MonthlySalary float64
}

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("%s | Full-time | Monthly salary %.2f", e.Name, e.MonthlySalary)
}

type PartTimeEmployee struct {
	Name                    string
	HourlyRate, HoursWorked float64
}

func (e PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("%s | Part-time | %.2f hours at %.2f | Pay %.2f", e.Name, e.HoursWorked, e.HourlyRate, e.HoursWorked*e.HourlyRate)
}

type Company struct{ Employees map[uint64]Employee }

func (c *Company) AddEmployee(id uint64, employee Employee) error {
	if id == 0 || employee == nil {
		return errors.New("invalid employee")
	}
	if c.Employees == nil {
		c.Employees = make(map[uint64]Employee)
	}
	if _, exists := c.Employees[id]; exists {
		return errors.New("employee ID already exists")
	}
	c.Employees[id] = employee
	return nil
}

func (c *Company) ListEmployees() []string {
	var ids []uint64
	for id := range c.Employees {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	var details []string
	for _, id := range ids {
		details = append(details, fmt.Sprintf("ID %d | %s", id, c.Employees[id].GetDetails()))
	}
	return details
}
