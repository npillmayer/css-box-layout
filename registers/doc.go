// Package registers provides immutable queues for material awaiting placement.
//
// A [Register] holds a single queue. A [RegisterBank] holds queues keyed by
// [RegisterID], such as body text and footnotes. Both zero values are ready
// to use. Append adds at the back, Prepend inserts at the front and Take
// removes the first item. First and Take report presence separately, so a
// stored zero value or nil is distinguishable from an empty queue.
//
// # Trying a placement
//
// Each update returns a new version. Keep the input as a checkpoint while
// trying a placement. Publish the returned version only when the item fits.
// If the caller splits an item, [RegisterBank.Prepend] puts the remaining
// material ahead of the next item in that flow.
//
// # Sharing versions
//
// Independent readers can derive versions concurrently. Coordinate writes to
// a shared variable when publishing a new version. Queues copy items as values
// of T. Slices, maps and pointers can still refer to shared data, which must
// remain read-only while any version uses it.
package registers
