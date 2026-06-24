package fetcher

const LinksQuery = `
	query searchObjectsV2($data: GetObjectsByAddressInputV2!) {
		searchObjectsV2(data: $data) {
		  ...StatusAndErrors
		  body {
			results {
			  code
			  updatedAt
			}
		   pagination {
			  page
			  pageSize
			  totalCount
			}
			  
		  }
		}
	  }
	  
	  fragment StatusAndErrors on INullResponse {
		success
		errors {
		  code
		  title
		  message
		  field
		}
	  }
	`


const BookingLinksQuery = `
	query searchBookingObjects($data: SearchBookingObjectsInput!) {
		searchBookingObjects(data: $data) {
		body {
			results {
				code
				updatedAt
			}
			pagination {
				page
				pageSize
				totalCount
			}
		}
	  }
	}
`

const CalendarQuery = `query GetCalendarAndRates($data: ObjectsCalendarGuestViewDataInput!) {
	objectsCalendarGuestView(data: $data) {
		uuid
		securityDeposit
		checkInTime
		checkOutTime
		earlyCheckIn
		lateCheckOut
		days { date, availableMinDays, toDayIsAvailableToBook, isUnlocked }
	}
	referenceSearchCurrencyRates { from, to, rate }
}`

const PriceQuery = `query objectsCalendarCheckPeriod($calendarUuid: UUID!, $data: ObjectsCalendarCheckPeriodDataInput!) {
	objectsCalendarCheckPeriod(calendarUuid: $calendarUuid, data: $data) {
		totalPrice
	}
}`