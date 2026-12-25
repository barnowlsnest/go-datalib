// Package ring provides a generic, thread-safe cache of the newest entries of a
// sequence, such as the records of a log or the points of a time series.
//
// Entries are keyed by a uint64 ID, and the ID picks the slot: id % capacity.
// Consecutive IDs therefore fill the slots in turn, and each new entry replaces
// the one that is exactly capacity older. There is no map and no list to
// maintain, and reads change nothing, so readers share a lock.
//
// Use it when IDs are sequential and readers want the newest entries. With
// sparse or random keys, IDs collide on some slots while others stay empty; use
// the lru package there, and to keep popular entries whatever their age.
package ring
