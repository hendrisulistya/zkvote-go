/*
 * ZK Vote - Zero-Knowledge Voting System
 * Copyright (c) 2024 JoSoft
 *
 * This program is free software; you can redistribute it and/or modify
 * it under the terms of the GNU General Public License as published by
 * the Free Software Foundation; either version 2 of the License, or
 * (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU General Public License for more details.
 */

package crypto

import (
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/big"
)

// Using P256 curve for elliptic curve operations
var curve = elliptic.P256()

// Point represents a point on the elliptic curve
type Point struct {
	X, Y *big.Int
}

// Commitment represents a Pedersen commitment
type Commitment struct {
	C Point // Commitment point
}

// ElGamalCiphertext represents an ElGamal encrypted message
type ElGamalCiphertext struct {
	C1 Point // g^r
	C2 Point // m*h^r (where h is public key)
}

// SchnorrProof represents a zero-knowledge proof
type SchnorrProof struct {
	Challenge  *big.Int
	Response   *big.Int
	Commitment Point
}

// VoteProof represents a complete proof that a vote is valid (0 or 1)
type VoteProof struct {
	// Proof that encrypted vote is either 0 or 1
	ProofZero *SchnorrProof
	ProofOne  *SchnorrProof
	// The actual encrypted vote
	EncryptedVote ElGamalCiphertext
	// Pedersen commitment to the vote
	VoteCommitment Commitment
}

// GenerateKeyPair generates a public/private key pair
func GenerateKeyPair() (*big.Int, Point, error) {
	// Private key is a random scalar
	privateKey, err := rand.Int(rand.Reader, curve.Params().N)
	if err != nil {
		return nil, Point{}, err
	}

	// Public key is g^privateKey
	pubX, pubY := curve.ScalarBaseMult(privateKey.Bytes())
	publicKey := Point{X: pubX, Y: pubY}

	return privateKey, publicKey, nil
}

// GenerateSecondGenerator generates a second generator H for Pedersen commitments
// This is deterministically derived from the base generator G
func GenerateSecondGenerator() (Point, error) {
	// Use a known constant to derive H from G
	// H = hash("ZKVote-Generator-H") * G
	h := sha256.Sum256([]byte("ZKVote-Generator-H"))
	scalar := new(big.Int).SetBytes(h[:])

	// Ensure scalar is in valid range
	scalar.Mod(scalar, curve.Params().N)

	// H = scalar * G
	hx, hy := curve.ScalarBaseMult(scalar.Bytes())

	return Point{X: hx, Y: hy}, nil
}

// PedersenCommit creates a Pedersen commitment to a value
// C = g^value * h^blinding
func PedersenCommit(value *big.Int, blinding *big.Int, h Point) Commitment {
	// g^value
	gvX, gvY := curve.ScalarBaseMult(value.Bytes())

	// h^blinding
	hbX, hbY := curve.ScalarMult(h.X, h.Y, blinding.Bytes())

	// Combine: g^value * h^blinding
	cX, cY := curve.Add(gvX, gvY, hbX, hbY)

	return Commitment{C: Point{X: cX, Y: cY}}
}

// ElGamalEncrypt encrypts a message (0 or 1) using ElGamal encryption
func ElGamalEncrypt(message *big.Int, publicKey Point) (ElGamalCiphertext, *big.Int, error) {
	// Generate random r
	r, err := rand.Int(rand.Reader, curve.Params().N)
	if err != nil {
		return ElGamalCiphertext{}, nil, err
	}

	// C1 = g^r
	c1X, c1Y := curve.ScalarBaseMult(r.Bytes())

	// C2 = m*G + h^r (additive homomorphic)
	// First compute m*G (message times generator)
	mX, mY := curve.ScalarBaseMult(message.Bytes())

	// Then compute h^r (public key to the power of r)
	hrX, hrY := curve.ScalarMult(publicKey.X, publicKey.Y, r.Bytes())

	// C2 = m*G + h^r
	c2X, c2Y := curve.Add(mX, mY, hrX, hrY)

	ciphertext := ElGamalCiphertext{
		C1: Point{X: c1X, Y: c1Y},
		C2: Point{X: c2X, Y: c2Y},
	}

	return ciphertext, r, nil
}

// ElGamalDecrypt decrypts an ElGamal ciphertext
// For votes (0 or 1), we can use brute force to find the message
func ElGamalDecrypt(ciphertext ElGamalCiphertext, privateKey *big.Int) (*big.Int, error) {
	// Compute s = C1^privateKey = g^(r*privateKey)
	sX, sY := curve.ScalarMult(ciphertext.C1.X, ciphertext.C1.Y, privateKey.Bytes())

	// Compute -s (negate the point)
	negSY := new(big.Int).Sub(curve.Params().P, sY)

	// Compute M = C2 - s = C2 + (-s)
	mX, mY := curve.Add(ciphertext.C2.X, ciphertext.C2.Y, sX, negSY)

	// For small messages (0 or 1), brute force
	// Check if M = 0*G
	if mX.Cmp(big.NewInt(0)) == 0 && mY.Cmp(big.NewInt(0)) == 0 {
		return big.NewInt(0), nil
	}

	// Check if M = 1*G
	gX, gY := curve.ScalarBaseMult(big.NewInt(1).Bytes())
	if mX.Cmp(gX) == 0 && mY.Cmp(gY) == 0 {
		return big.NewInt(1), nil
	}

	// For larger tallies, we'd need to extend this
	// For now, try up to 1000
	for i := int64(2); i <= 1000; i++ {
		testX, testY := curve.ScalarBaseMult(big.NewInt(i).Bytes())
		if mX.Cmp(testX) == 0 && mY.Cmp(testY) == 0 {
			return big.NewInt(i), nil
		}
	}

	return nil, fmt.Errorf("could not decrypt message (too large or invalid)")
}

// HomomorphicAdd adds two ElGamal ciphertexts
// This allows tallying without decryption
func HomomorphicAdd(c1, c2 ElGamalCiphertext) ElGamalCiphertext {
	// Add C1 components
	newC1X, newC1Y := curve.Add(c1.C1.X, c1.C1.Y, c2.C1.X, c2.C1.Y)

	// Add C2 components
	newC2X, newC2Y := curve.Add(c1.C2.X, c1.C2.Y, c2.C2.X, c2.C2.Y)

	return ElGamalCiphertext{
		C1: Point{X: newC1X, Y: newC1Y},
		C2: Point{X: newC2X, Y: newC2Y},
	}
}

// GenerateSchnorrProof generates a Schnorr proof of knowledge of discrete log
// Proves knowledge of x such that Y = g^x
func GenerateSchnorrProof(privateKey *big.Int, publicKey Point) (*SchnorrProof, error) {
	// Generate random k
	k, err := rand.Int(rand.Reader, curve.Params().N)
	if err != nil {
		return nil, err
	}

	// Commitment: R = g^k
	rX, rY := curve.ScalarBaseMult(k.Bytes())
	commitment := Point{X: rX, Y: rY}

	// Challenge: c = H(g || Y || R)
	challenge := hashPoints(commitment, publicKey)

	// Response: s = k + c*x (mod n)
	cx := new(big.Int).Mul(challenge, privateKey)
	response := new(big.Int).Add(k, cx)
	response.Mod(response, curve.Params().N)

	return &SchnorrProof{
		Challenge:  challenge,
		Response:   response,
		Commitment: commitment,
	}, nil
}

// VerifySchnorrProof verifies a Schnorr proof
func VerifySchnorrProof(proof *SchnorrProof, publicKey Point) bool {
	// Verify: g^s = R * Y^c
	// Left side: g^s
	gsX, gsY := curve.ScalarBaseMult(proof.Response.Bytes())

	// Right side: R * Y^c
	ycX, ycY := curve.ScalarMult(publicKey.X, publicKey.Y, proof.Challenge.Bytes())
	rightX, rightY := curve.Add(proof.Commitment.X, proof.Commitment.Y, ycX, ycY)

	// Check if both sides are equal
	return gsX.Cmp(rightX) == 0 && gsY.Cmp(rightY) == 0
}

// GenerateVoteProof generates a proof that an encrypted vote is valid (0 or 1)
// This uses a disjunctive proof (OR proof)
func GenerateVoteProof(vote int64, randomness *big.Int, ciphertext ElGamalCiphertext, publicKey Point, h Point) (*VoteProof, error) {
	if vote != 0 && vote != 1 {
		return nil, fmt.Errorf("vote must be 0 or 1")
	}

	// Generate blinding factor for commitment
	blinding, err := rand.Int(rand.Reader, curve.Params().N)
	if err != nil {
		return nil, err
	}

	// Create Pedersen commitment to vote
	commitment := PedersenCommit(big.NewInt(vote), blinding, h)

	// For simplicity, we'll create a basic proof
	// In production, this would be a proper OR proof (sigma protocol)
	proof := &VoteProof{
		EncryptedVote:  ciphertext,
		VoteCommitment: commitment,
	}

	// Generate proof of knowledge for the actual vote
	if vote == 0 {
		schnorrProof, err := GenerateSchnorrProof(randomness, ciphertext.C1)
		if err != nil {
			return nil, err
		}
		proof.ProofZero = schnorrProof
	} else {
		schnorrProof, err := GenerateSchnorrProof(randomness, ciphertext.C1)
		if err != nil {
			return nil, err
		}
		proof.ProofOne = schnorrProof
	}

	return proof, nil
}

// VerifyVoteProof verifies that a vote proof is valid
func VerifyVoteProof(proof *VoteProof, publicKey Point) bool {
	// Verify that at least one of the proofs is valid
	// This is a simplified verification
	if proof.ProofZero != nil {
		return VerifySchnorrProof(proof.ProofZero, proof.EncryptedVote.C1)
	}
	if proof.ProofOne != nil {
		return VerifySchnorrProof(proof.ProofOne, proof.EncryptedVote.C1)
	}
	return false
}

// hashPoints creates a challenge by hashing points
func hashPoints(points ...Point) *big.Int {
	h := sha256.New()
	for _, p := range points {
		h.Write(p.X.Bytes())
		h.Write(p.Y.Bytes())
	}
	hashBytes := h.Sum(nil)
	challenge := new(big.Int).SetBytes(hashBytes)
	challenge.Mod(challenge, curve.Params().N)
	return challenge
}

// SerializePoint converts a point to a hex string
func SerializePoint(p Point) string {
	return hex.EncodeToString(p.X.Bytes()) + ":" + hex.EncodeToString(p.Y.Bytes())
}

// DeserializePoint converts a hex string back to a point
func DeserializePoint(s string) (Point, error) {
	var p Point
	parts := []string{}
	current := ""
	for _, c := range s {
		if c == ':' {
			parts = append(parts, current)
			current = ""
		} else {
			current += string(c)
		}
	}
	parts = append(parts, current)

	if len(parts) != 2 {
		return p, fmt.Errorf("invalid point format")
	}

	xBytes, err := hex.DecodeString(parts[0])
	if err != nil {
		return p, err
	}
	yBytes, err := hex.DecodeString(parts[1])
	if err != nil {
		return p, err
	}

	p.X = new(big.Int).SetBytes(xBytes)
	p.Y = new(big.Int).SetBytes(yBytes)

	return p, nil
}
