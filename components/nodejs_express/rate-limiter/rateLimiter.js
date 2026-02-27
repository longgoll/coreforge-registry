/**
 * Rate Limiter Middleware
 * 
 * Protects your API from abuse by limiting the number of requests
 * per IP address within a time window.
 * 
 * Usage:
 *   const { apiLimiter, authLimiter } = require('./middlewares/rateLimiter');
 *   app.use('/api/', apiLimiter);
 *   app.use('/api/auth/', authLimiter);
 * 
 * @module middlewares/rateLimiter
 */

const rateLimit = require('express-rate-limit');

// ──────────────────────────────────────────────────────────────
// General API Rate Limiter
// ──────────────────────────────────────────────────────────────

/**
 * General rate limiter for all API endpoints.
 * Default: 100 requests per 15 minutes per IP.
 */
const apiLimiter = rateLimit({
    windowMs: parseInt(process.env.RATE_LIMIT_WINDOW_MS, 10) || 15 * 60 * 1000,
    max: parseInt(process.env.RATE_LIMIT_MAX, 10) || 100,
    standardHeaders: true,  // Return rate limit info in `RateLimit-*` headers
    legacyHeaders: false,   // Disable `X-RateLimit-*` headers

    message: {
        status: 429,
        error: 'Too Many Requests',
        message: 'You have exceeded the rate limit. Please try again later.',
    },

    // Skip rate limiting for trusted IPs (optional)
    skip: (req) => {
        const trustedIps = (process.env.RATE_LIMIT_TRUSTED_IPS || '').split(',').filter(Boolean);
        return trustedIps.includes(req.ip);
    },
});

// ──────────────────────────────────────────────────────────────
// Strict Rate Limiter for Auth Endpoints
// ──────────────────────────────────────────────────────────────

/**
 * Stricter rate limiter for authentication endpoints (login, register).
 * Default: 10 requests per 15 minutes per IP.
 */
const authLimiter = rateLimit({
    windowMs: 15 * 60 * 1000,
    max: parseInt(process.env.AUTH_RATE_LIMIT_MAX, 10) || 10,
    standardHeaders: true,
    legacyHeaders: false,

    message: {
        status: 429,
        error: 'Too Many Requests',
        message: 'Too many authentication attempts. Please try again after 15 minutes.',
    },

    // Use a custom key generator (e.g., combine IP + username)
    keyGenerator: (req) => {
        return req.body?.email
            ? `${req.ip}-${req.body.email}`
            : req.ip;
    },
});

module.exports = { apiLimiter, authLimiter };
