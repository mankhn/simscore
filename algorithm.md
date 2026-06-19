# simscore: Dual-SimHash Dedup-Scoring

This algorithm filters similar or duplicated content by giving each item a
**similarity score**, then letting the client set a threshold to control how
strict similarity filtering should be.

It makes duplication filtering follow client preference while keeping the data
whole.

## Steps

1. **Group with a SimHash** — hash each text with a SimHash algorithm (e.g.
   64-bit) and group items whose hashes are close (differ by only a few bits).
   Similar texts get similar hashes, so look-alikes land in the same group.

2. **Bucket with a second hash** — inside each group, group again by a different
   SimHash (e.g. 8-bit) and split (batch) the data into them. This avoids accidental
   matches, where two totally different texts generate the same hash.

3. **Sort each batch** — sort each batch by preference.

4. **Score against the top element** — the top element gets score `0`. Compare
   every other item with the top and set its similarity score, by any chosen
   algorithm. Example: `0` (completely different) to `100` (identical).

## Note

In some specific cases, you can normalize the text before processing, such as converting it to lowercase, translating it, removing articles and prepositions, and cleaning unnecessary characters.


## Result

Every item now has a **score**, and the client keeps items below the threshold
(the rest are too similar and get filtered out):

```
score < 50  →  keeps mostly unique, non-similar content
score < 90  →  also shows items up to 90% similar
```

That's the algorithm. Lower the threshold for more unique data, raise it to show
more similar content.
