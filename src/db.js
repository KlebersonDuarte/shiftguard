// Sample data-access helpers used to exercise the security pipeline.
// Every query uses placeholders; user input is never concatenated into SQL.

function findUserByEmail(db, email) {
  return db.prepare('SELECT id, email, role FROM users WHERE email = ?').get(email);
}

function searchProductsByName(db, term) {
  return db
    .prepare('SELECT id, name, price FROM products WHERE name LIKE ?')
    .all(`%${term}%`);
}

module.exports = { findUserByEmail, searchProductsByName };
