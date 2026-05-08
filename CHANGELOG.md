# Changelog

All notable changes to this project will be documented in this file.

---

## [Unreleased]

### Added

* Initial driver structure
* DSN parser
* Basic query support

### Changed

* N/A

### Fixed

* N/A

---

## [0.1.1] - 2025-12-01

### Added
- Beta version with core functionality
- Basic connection establishment
- Simple query execution
- Row scanning capabilities

### Changed
- N/A (initial release)

### Fixed
- N/A (initial release)

### Security
- Added TLS support for secure connections
- Password encryption in connection strings

---

## [0.1.0] - 2025-06-03

### Added
- Initial release of pure Go driver for GBase8s database
- Support for basic database operations (Connect, Query, Exec)
- Connection pooling support
- Context support for timeout and cancellation
- Prepared statements
- Transaction support (BEGIN, COMMIT, ROLLBACK)
- Data type mapping for GBase8s native types
- TLS/SSL encrypted connections
- Connection parameters: host, port, database, user, password, charset
- Support for multiple result sets
- Batch insert support
