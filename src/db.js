// DEMO ONLY (insecure on purpose): user input concatenated into SQL.
// The ShiftGuard pipeline must flag this and block the pull request.

function findUserByEmail(db, email) {
  return db
    .prepare("SELECT id, email, role FROM users WHERE email = '" + email + "'")
    .get();
}

module.exports = { findUserByEmail };
