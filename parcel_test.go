package main

import (
	"database/sql"
	"errors"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

var (
	randSource = rand.NewSource(time.Now().UnixNano())
	randRange  = rand.New(randSource)
)

func getTestParcel() Parcel {
	return Parcel{
		Client:    randRange.Intn(10_000_000),
		Status:    ParcelStatusRegistered,
		Address:   "test",
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

func getTestStore(t *testing.T) ParcelStore {
	t.Helper()

	src, err := os.ReadFile("tracker.db")
	require.NoError(t, err)

	dbPath := filepath.Join(t.TempDir(), "tracker.db")
	err = os.WriteFile(dbPath, src, 0o600)
	require.NoError(t, err)

	db, err := sql.Open("sqlite", dbPath)
	require.NoError(t, err)

	t.Cleanup(func() {
		require.NoError(t, db.Close())
	})

	return NewParcelStore(db)
}

func requireSameParcel(t *testing.T, expected Parcel, actual Parcel) {
	t.Helper()

	require.Equal(t, expected.Number, actual.Number)
	require.Equal(t, expected.Client, actual.Client)
	require.Equal(t, expected.Status, actual.Status)
	require.Equal(t, expected.Address, actual.Address)
	require.Equal(t, expected.CreatedAt, actual.CreatedAt)
}

func TestAddGetDelete(t *testing.T) {
	store := getTestStore(t)
	parcel := getTestParcel()

	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.NotZero(t, id)

	parcel.Number = id

	storedParcel, err := store.Get(id)
	require.NoError(t, err)
	requireSameParcel(t, parcel, storedParcel)

	err = store.Delete(id)
	require.NoError(t, err)

	_, err = store.Get(id)
	require.ErrorIs(t, err, sql.ErrNoRows)
}

func TestSetAddress(t *testing.T) {
	store := getTestStore(t)
	parcel := getTestParcel()

	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.NotZero(t, id)
	t.Cleanup(func() {
		_ = store.Delete(id)
	})

	newAddress := "new test address"
	err = store.SetAddress(id, newAddress)
	require.NoError(t, err)

	storedParcel, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, newAddress, storedParcel.Address)
}

func TestSetAddressOnlyForRegisteredParcel(t *testing.T) {
	store := getTestStore(t)
	parcel := getTestParcel()

	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.NotZero(t, id)

	err = store.SetStatus(id, ParcelStatusSent)
	require.NoError(t, err)

	err = store.SetAddress(id, "new test address")
	require.NoError(t, err)

	storedParcel, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, parcel.Address, storedParcel.Address)
}

func TestSetStatus(t *testing.T) {
	store := getTestStore(t)
	parcel := getTestParcel()

	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.NotZero(t, id)

	err = store.SetStatus(id, ParcelStatusSent)
	require.NoError(t, err)

	storedParcel, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, ParcelStatusSent, storedParcel.Status)
}

func TestDeleteOnlyForRegisteredParcel(t *testing.T) {
	store := getTestStore(t)
	parcel := getTestParcel()

	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.NotZero(t, id)

	err = store.SetStatus(id, ParcelStatusSent)
	require.NoError(t, err)

	err = store.Delete(id)
	require.NoError(t, err)

	storedParcel, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, id, storedParcel.Number)
}

func TestGetByClient(t *testing.T) {
	store := getTestStore(t)

	parcels := []Parcel{
		getTestParcel(),
		getTestParcel(),
		getTestParcel(),
	}
	parcelMap := map[int]Parcel{}

	client := randRange.Intn(10_000_000)
	for i := 0; i < len(parcels); i++ {
		parcels[i].Client = client

		id, err := store.Add(parcels[i])
		require.NoError(t, err)
		require.NotZero(t, id)

		parcels[i].Number = id
		parcelMap[id] = parcels[i]
	}

	storedParcels, err := store.GetByClient(client)
	require.NoError(t, err)
	require.Len(t, storedParcels, len(parcels))

	for _, parcel := range storedParcels {
		expectedParcel, ok := parcelMap[parcel.Number]
		require.True(t, ok)
		requireSameParcel(t, expectedParcel, parcel)
	}
}

func TestGetReturnsErrNoRowsForMissingParcel(t *testing.T) {
	store := getTestStore(t)

	_, err := store.Get(-1)
	require.True(t, errors.Is(err, sql.ErrNoRows))
}
