package repositories

type Viewer struct {
	ID      uint64
	IsAdmin bool
}

const visibilityJoin = `CROSS JOIN LATERAL (
	SELECT users.is_public OR ? OR users.id = ? OR EXISTS (
		SELECT 1 FROM registrations mine
		JOIN registrations theirs ON theirs.match_id = mine.match_id
		JOIN matches shared ON shared.id = mine.match_id
		WHERE mine.user_id = ? AND mine.status = 'confirmed'
		  AND theirs.user_id = users.id AND theirs.status = 'confirmed'
		  AND shared.status <> 'cancelled'
	) AS visible
) visibility`
