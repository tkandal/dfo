package models

import (
	"encoding/json"
	"time"
)

/*
 * Copyright (c) 2023-2026 Norwegian University of Science and Technology
 */

const (
	dateFormat = "2006-01-02"
)

type Date struct {
	Valid bool
	Time  time.Time
}

func (d Date) MarshalJSON() ([]byte, error) {
	return []byte(d.Time.Format(dateFormat)), nil
}

func (d *Date) UnmarshalJSON(v []byte) error {
	var err error
	var s string
	if err = json.Unmarshal(v, &s); err != nil {
		d.Valid = false
		return err
	}
	var t time.Time
	if len(s) > 0 {
		t, err = time.Parse(dateFormat, s)
	} else {
		t = time.Time{}
	}
	d.Valid = err == nil
	d.Time = t
	return err
}

// StillingResponse is returned when fetching positions from DFO/SAP REST-API.
type StillingResponse struct {
	Stilling []*Stilling `json:"stilling"`
}

func (sr *StillingResponse) String() string {
	return toString(sr)
}

// Stilling is a position from DFØ/SAP REST-API.
type Stilling struct {
	ID                int64                `json:"id"`
	Stillingsnavn     string               `json:"stillingsnavn"`
	Stillingskode     int64                `json:"stillingskode"`
	KodeKnytningStart Date                 `json:"kodeKnytningStart"`
	KodeKnytningSlutt Date                 `json:"kodeKnytningSlutt"`
	Stillingstittel   string               `json:"stillingstittel"`
	OrganisasjonID    int64                `json:"organisasjon_id"`
	OrgKnytningStart  Date                 `json:"orgKnytningStart"`
	OrgKnytningSlutt  Date                 `json:"orgKnytningSlutt"`
	Yrkeskode         string               `json:"yrkeskode"`
	Yrkeskodetekst    string               `json:"yrkeskodetekst"`
	Bistilling        bool                 `json:"bistilling"`
	Innehaver         []*Innehaver         `json:"innehaver"`
	Stillingskat      []*StillingsKategori `json:"stillingskat"`
	Finansiering      []Finansiering       `json:"finansiering"`
}

func (s *Stilling) String() string {
	return toString(s)
}

// Innehaver is a person that has a given position.
type Innehaver struct {
	InnehaverAnsattnr  string `json:"innehaverAnsattnr"`
	InnehaverStartdato Date   `json:"innehaverStartdato"`
	InnehaverSluttdato Date   `json:"innehaverSluttdato"`
}

func (i *Innehaver) String() string {
	return toString(i)
}

// StillingsKategori is a position category from DFØ/SAP REST-API.
type StillingsKategori struct {
	StillingskatID        int64  `json:"stillingskatId"`
	StillingskatStartdato Date   `json:"stillingskatStartdato"`
	StillingskatSluttdato Date   `json:"stillingskatSluttdato"`
	StillingskatBetegn    string `json:"stillingskatBetegn"`
}

func (s *StillingsKategori) String() string {
	return toString(s)
}

// Finansiering contains information about the funding of a position.
type Finansiering struct {
	FinansieringstypeID     int64  `json:"finansieringstypeId"`
	Finansieringskode       string `json:"finansieringskode"`
	FinansieringStartdato   Date   `json:"finansieringStartdato"`
	FinansieringSluttdato   Date   `json:"finansieringSluttdato"`
	Finansieringsbetegnelse string `json:"finansieringsbetegnelse"`
	Finansieringsprosent    string `json:"finansieringsprosent"`
}

func (f *Finansiering) String() string {
	return toString(f)
}
