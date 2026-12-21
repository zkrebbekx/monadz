package monadz

import "fmt"

// Either holds a value of type L (Left) or a value of type R (Right).
//
// Use Either when both outcomes are valid and carry their own data, for
// example Either[Paywall, Grant]. For "a value or an error", use Result.
//
// Either is right-biased: Map and AndThen work on the Right value, as in
// Haskell and Scala. The zero value is Left(zero L).
type Either[L, R any] struct {
	left    L
	right   R
	isRight bool
}

// Left returns an Either that holds the Left value l. Go cannot infer R, so
// write both type arguments: monadz.Left[Paywall, Grant](p).
func Left[L, R any](l L) Either[L, R] { return Either[L, R]{left: l} }

// Right returns an Either that holds the Right value r. Go cannot infer L,
// so write it: monadz.Right[Paywall](grant).
func Right[L, R any](r R) Either[L, R] { return Either[L, R]{right: r, isRight: true} }

// IsLeft reports whether the Either holds a Left value.
func (e Either[L, R]) IsLeft() bool { return !e.isRight }

// IsRight reports whether the Either holds a Right value.
func (e Either[L, R]) IsRight() bool { return e.isRight }

// IsLeftAnd reports whether the Either holds a Left value that satisfies pred.
func (e Either[L, R]) IsLeftAnd(pred func(L) bool) bool { return !e.isRight && pred(e.left) }

// IsRightAnd reports whether the Either holds a Right value that satisfies pred.
func (e Either[L, R]) IsRightAnd(pred func(R) bool) bool { return e.isRight && pred(e.right) }

// Left returns the Left value as an Option. (Haskell: leftToMaybe, in the
// either package.)
func (e Either[L, R]) Left() Option[L] { return FromTuple(e.left, !e.isRight) }

// Right returns the Right value as an Option. (Haskell: rightToMaybe, in the
// either package.)
func (e Either[L, R]) Right() Option[R] { return FromTuple(e.right, e.isRight) }

// Unpack returns the Left value, the Right value, and true if the Either
// holds a Right value. The value on the other side is its zero value.
func (e Either[L, R]) Unpack() (left L, right R, isRight bool) { return e.left, e.right, e.isRight }

// LeftOr returns the Left value, or fallback. (Haskell: fromLeft.)
func (e Either[L, R]) LeftOr(fallback L) L {
	if e.isRight {
		return fallback
	}
	return e.left
}

// RightOr returns the Right value, or fallback. (Haskell: fromRight.)
func (e Either[L, R]) RightOr(fallback R) R {
	if !e.isRight {
		return fallback
	}
	return e.right
}

// LeftOrElse returns the Left value, or f applied to the Right value.
func (e Either[L, R]) LeftOrElse(f func(R) L) L {
	if e.isRight {
		return f(e.right)
	}
	return e.left
}

// RightOrElse returns the Right value, or f applied to the Left value.
func (e Either[L, R]) RightOrElse(f func(L) R) R {
	if !e.isRight {
		return f(e.left)
	}
	return e.right
}

// MapOr applies f to the Right value, or returns fallback for a Left.
// (Rust: Option::map_or; Haskell: either (const fallback) f.)
func (e Either[L, R]) MapOr[U any](fallback U, f func(R) U) U {
	if !e.isRight {
		return fallback
	}
	return f(e.right)
}

// Inspect calls f with the Right value, if any, and returns the Either
// unchanged.
func (e Either[L, R]) Inspect(f func(R)) Either[L, R] {
	if e.isRight {
		f(e.right)
	}
	return e
}

// InspectLeft calls f with the Left value, if any, and returns the Either
// unchanged.
func (e Either[L, R]) InspectLeft(f func(L)) Either[L, R] {
	if !e.isRight {
		f(e.left)
	}
	return e
}

// Map applies f to the Right value. (Haskell: fmap.)
func (e Either[L, R]) Map[R2 any](f func(R) R2) Either[L, R2] {
	if !e.isRight {
		return Left[L, R2](e.left)
	}
	return Right[L](f(e.right))
}

// MapLeft applies f to the Left value. (Haskell Bifunctor: first.)
func (e Either[L, R]) MapLeft[L2 any](f func(L) L2) Either[L2, R] {
	if e.isRight {
		return Right[L2](e.right)
	}
	return Left[L2, R](f(e.left))
}

// BiMap applies onLeft or onRight to the value. (Haskell Bifunctor: bimap.)
func (e Either[L, R]) BiMap[L2, R2 any](onLeft func(L) L2, onRight func(R) R2) Either[L2, R2] {
	if e.isRight {
		return Right[L2](onRight(e.right))
	}
	return Left[L2, R2](onLeft(e.left))
}

// AndThen applies f to the Right value and returns its Either. This is the
// monad bind. (Haskell: >>=.)
func (e Either[L, R]) AndThen[R2 any](f func(R) Either[L, R2]) Either[L, R2] {
	if !e.isRight {
		return Left[L, R2](e.left)
	}
	return f(e.right)
}

// OrElse applies f to the Left value and returns its Either. Use it to
// recover from a Left.
func (e Either[L, R]) OrElse[L2 any](f func(L) Either[L2, R]) Either[L2, R] {
	if e.isRight {
		return Right[L2](e.right)
	}
	return f(e.left)
}

// Match calls onLeft or onRight and returns the result. (Haskell: either.)
func (e Either[L, R]) Match[U any](onLeft func(L) U, onRight func(R) U) U {
	if e.isRight {
		return onRight(e.right)
	}
	return onLeft(e.left)
}

// Swap returns the Either with Left and Right exchanged.
func (e Either[L, R]) Swap() Either[R, L] {
	if e.isRight {
		return Left[R, L](e.right)
	}
	return Right[R](e.left)
}

// String returns "Left(<value>)" or "Right(<value>)".
func (e Either[L, R]) String() string {
	if e.isRight {
		return fmt.Sprintf("Right(%v)", printable(e.right))
	}
	return fmt.Sprintf("Left(%v)", printable(e.left))
}
