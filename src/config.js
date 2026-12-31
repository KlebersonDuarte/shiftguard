// DEMO ONLY: fake, non-functional values committed on purpose so the secret
// scanner has something to catch. These are not real credentials.
module.exports = {
  // Hardcoded application token (fake) — flagged by Gitleaks (generic-api-key).
  apiToken: 'z9Xk2Lp7Qw4Tn8Rv3Bm6Hs1Yd5Fg0Jc',
  // AWS documentation example key: Gitleaks intentionally ignores well-known
  // public examples, so this one is NOT flagged. A useful false-positive lesson.
  awsAccessKeyId: 'AKIAIOSFODNN7EXAMPLE',
};
