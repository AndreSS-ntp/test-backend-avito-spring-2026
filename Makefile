.PHONY: up seed

up:
	docker-compose up --build

seed:
	@bash -c '\
		set -e; \
		BASE=http://localhost:8080; \
		\
		echo ">>> Getting tokens..."; \
		ADMIN_TOKEN=$$(curl -sf -X POST $$BASE/dummyLogin \
			-H "Content-Type: application/json" \
			-d "{\"role\":\"admin\"}" | jq -r ".token"); \
		USER_TOKEN=$$(curl -sf -X POST $$BASE/dummyLogin \
			-H "Content-Type: application/json" \
			-d "{\"role\":\"user\"}" | jq -r ".token"); \
		\
		echo ">>> Creating rooms..."; \
		ROOM1_ID=$$(curl -sf -X POST $$BASE/rooms/create \
			-H "Content-Type: application/json" \
			-H "Authorization: Bearer $$ADMIN_TOKEN" \
			-d "{\"name\":\"Переговорная Альфа\",\"description\":\"Большой зал на 10 человек\",\"capacity\":10}" \
			| jq -r ".room.id"); \
		ROOM2_ID=$$(curl -sf -X POST $$BASE/rooms/create \
			-H "Content-Type: application/json" \
			-H "Authorization: Bearer $$ADMIN_TOKEN" \
			-d "{\"name\":\"Переговорная Бета\",\"description\":\"Малый зал на 4 человека\",\"capacity\":4}" \
			| jq -r ".room.id"); \
		ROOM3_ID=$$(curl -sf -X POST $$BASE/rooms/create \
			-H "Content-Type: application/json" \
			-H "Authorization: Bearer $$ADMIN_TOKEN" \
			-d "{\"name\":\"Переговорная Гамма\",\"capacity\":6}" \
			| jq -r ".room.id"); \
		echo "  Room 1: $$ROOM1_ID"; \
		echo "  Room 2: $$ROOM2_ID"; \
		echo "  Room 3: $$ROOM3_ID"; \
		\
		echo ">>> Creating schedules..."; \
		curl -sf -X POST $$BASE/rooms/$$ROOM1_ID/schedule/create \
			-H "Content-Type: application/json" \
			-H "Authorization: Bearer $$ADMIN_TOKEN" \
			-d "{\"daysOfWeek\":[1,2,3,4,5],\"startTime\":\"09:00\",\"endTime\":\"18:00\"}" \
			| jq -c ".schedule | {id,daysOfWeek,startTime,endTime}"; \
		curl -sf -X POST $$BASE/rooms/$$ROOM2_ID/schedule/create \
			-H "Content-Type: application/json" \
			-H "Authorization: Bearer $$ADMIN_TOKEN" \
			-d "{\"daysOfWeek\":[1,2,3,4,5,6],\"startTime\":\"08:00\",\"endTime\":\"20:00\"}" \
			| jq -c ".schedule | {id,daysOfWeek,startTime,endTime}"; \
		curl -sf -X POST $$BASE/rooms/$$ROOM3_ID/schedule/create \
			-H "Content-Type: application/json" \
			-H "Authorization: Bearer $$ADMIN_TOKEN" \
			-d "{\"daysOfWeek\":[1,3,5],\"startTime\":\"10:00\",\"endTime\":\"16:00\"}" \
			| jq -c ".schedule | {id,daysOfWeek,startTime,endTime}"; \
		\
		echo ">>> Creating bookings..."; \
		SLOT1_ID=$$(curl -sf "$$BASE/rooms/$$ROOM1_ID/slots/list?date=2026-04-06" \
			-H "Authorization: Bearer $$USER_TOKEN" | jq -r ".slots[0].id"); \
		SLOT2_ID=$$(curl -sf "$$BASE/rooms/$$ROOM1_ID/slots/list?date=2026-04-06" \
			-H "Authorization: Bearer $$USER_TOKEN" | jq -r ".slots[2].id"); \
		SLOT3_ID=$$(curl -sf "$$BASE/rooms/$$ROOM2_ID/slots/list?date=2026-04-07" \
			-H "Authorization: Bearer $$USER_TOKEN" | jq -r ".slots[1].id"); \
		curl -sf -X POST $$BASE/bookings/create \
			-H "Content-Type: application/json" \
			-H "Authorization: Bearer $$USER_TOKEN" \
			-d "{\"slotId\":\"$$SLOT1_ID\"}" \
			| jq -c ".booking | {id,slotId,status}"; \
		curl -sf -X POST $$BASE/bookings/create \
			-H "Content-Type: application/json" \
			-H "Authorization: Bearer $$USER_TOKEN" \
			-d "{\"slotId\":\"$$SLOT2_ID\"}" \
			| jq -c ".booking | {id,slotId,status}"; \
		curl -sf -X POST $$BASE/bookings/create \
			-H "Content-Type: application/json" \
			-H "Authorization: Bearer $$USER_TOKEN" \
			-d "{\"slotId\":\"$$SLOT3_ID\"}" \
			| jq -c ".booking | {id,slotId,status}"; \
		\
		echo ">>> Seed complete."; \
		echo "    Rooms: 3 | Schedules: 3 | Bookings: 3"; \
	'
