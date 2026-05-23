package main

import (
	"database/sql"
	"math/rand"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	// randSource источник псевдо случайных чисел.
	// Для повышения уникальности в качестве seed
	// используется текущее время в unix формате (в виде числа)
	randSource = rand.NewSource(time.Now().UnixNano())
	// randRange использует randSource для генерации случайных чисел
	randRange = rand.New(randSource)
)

// getTestParcel возвращает тестовую посылку
func getTestParcel() Parcel {
	return Parcel{
		Client:    1000,
		Status:    ParcelStatusRegistered,
		Address:   "test",
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

// TestAddGetDelete проверяет добавление, получение и удаление посылки
func TestAddGetDelete(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db")
	require.NoError(t, err)
	store := NewParcelStore(db)
	testParcel := getTestParcel()

	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
	var idOfTestParsel int
	t.Run("добавление", func(t *testing.T) {
		idOfTestParsel, err = store.Add(testParcel)
		require.NoError(t, err)
		require.Greater(t, idOfTestParsel, 0)
	})

	// get
	// получите только что добавленную посылку, убедитесь в отсутствии ошибки
	// проверьте, что значения всех полей в полученном объекте совпадают со значениями полей в переменной testParcel
	t.Run("получение", func(t *testing.T) {
		gotParcel, err := store.Get(idOfTestParsel)
		require.NoError(t, err)
		assert.Equal(t, testParcel.Client, gotParcel.Client)
		assert.Equal(t, testParcel.CreatedAt, gotParcel.CreatedAt)
		assert.Equal(t, testParcel.Address, gotParcel.Address)
		assert.Equal(t, testParcel.Status, gotParcel.Status)

	})

	// delete
	// удалите добавленную посылку, убедитесь в отсутствии ошибки
	// проверьте, что посылку больше нельзя получить из БД
	t.Run("удаление", func(t *testing.T) {
		err := store.Delete(idOfTestParsel)
		require.NoError(t, err)
		_, err = store.Get(idOfTestParsel)
		assert.Error(t, err)
	})
}

// TestSetAddress проверяет обновление адреса
func TestSetAddress(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db") // настройте подключение к БД
	if err != nil {
		t.Error("ошибка подключения к бд")
	}
	store := NewParcelStore(db)
	testParcel := getTestParcel()

	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
	var idOfTestParsel int
	t.Run("добавление", func(t *testing.T) {
		idOfTestParsel, err = store.Add(testParcel)
		require.NoError(t, err)
		require.Greater(t, idOfTestParsel, 0)
	})

	// set address
	// обновите адрес, убедитесь в отсутствии ошибки
	newAddress := "new test address"
	t.Run("обновление адреса", func(t *testing.T) {
		err := store.SetAddress(idOfTestParsel, newAddress)
		assert.NoError(t, err)
		addedParcel, err := store.Get(idOfTestParsel)
		require.Equal(t, addedParcel.Address, newAddress, "ошибка в обновлении адреса")
	})

}

// TestSetStatus проверяет обновление статуса
func TestSetStatus(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db")
	require.NoError(t, err, "не удалось подключиться к БД")
	store := NewParcelStore(db)
	testParcel := getTestParcel()

	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
	var idOfTestParsel int
	t.Run("добавление", func(t *testing.T) {
		idOfTestParsel, err = store.Add(testParcel)
		require.NoError(t, err)
		require.Greater(t, idOfTestParsel, 0)
	})

	// set status
	// обновите статус, убедитесь в отсутствии ошибки
	newStatus := "in_transit"
	t.Run("обновление статуса", func(t *testing.T) {
		err := store.SetStatus(idOfTestParsel, newStatus)
		assert.NoError(t, err)
	})
	// check
	// получите добавленную посылку и убедитесь, что статус обновился
	addedParcel, err := store.Get(idOfTestParsel)
	require.NoError(t, err)
	require.Equal(t, addedParcel.Status, newStatus, "ошибка в обновлении адреса")
}

// TestGetByClient проверяет получение посылок по идентификатору клиента
func TestGetByClient(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db")
	require.NoError(t, err, "не удалось подключиться к БД")
	store := NewParcelStore(db)

	parcels := []Parcel{
		getTestParcel(),
		getTestParcel(),
		getTestParcel(),
	}
	parcelMap := map[int]Parcel{}

	// задаём всем посылкам один и тот же идентификатор клиента
	client := randRange.Intn(10_000_000)
	parcels[0].Client = client
	parcels[1].Client = client
	parcels[2].Client = client

	// add
	for i := 0; i < len(parcels); i++ {
		id, err := store.Add(parcels[i]) // добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
		require.NoError(t, err)
		// обновляем идентификатор добавленной у посылки
		parcels[i].Number = id

		// сохраняем добавленную посылку в структуру map, чтобы её можно было легко достать по идентификатору посылки
		parcelMap[id] = parcels[i]
	}

	// get by client
	storedParcels, err := store.GetByClient(client)
	require.NoError(t, err) // получите список посылок по идентификатору клиента, сохранённого в переменной client
	// убедитесь в отсутствии ошибки
	// убедитесь, что количество полученных посылок совпадает с количеством добавленных
	assert.Equal(t, len(parcelMap), len(storedParcels))

	// check
	for _, testParcel := range storedParcels {
		// в parcelMap лежат добавленные посылки, ключ - идентификатор посылки, значение - сама посылка
		// убедитесь, что все посылки из storedParcels есть в parcelMap
		// убедитесь, что значения полей полученных посылок заполнены верно
		_, ok := parcelMap[testParcel.Number]
		assert.True(t, ok)
	}
}
