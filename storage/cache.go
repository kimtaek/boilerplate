package storage

// Authorization is read from the database on each request so role changes and
// token revocation take effect immediately; no authorization cache is retained.
