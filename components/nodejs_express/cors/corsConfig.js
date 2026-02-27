/**
 * CORS Configuration Middleware
 * 
 * Configures Cross-Origin Resource Sharing (CORS) for your Express app.
 * Customize the options below to match your needs.
 * 
 * Usage:
 *   const { corsMiddleware } = require('./middlewares/corsConfig');
 *   app.use(corsMiddleware);
 * 
 * @module middlewares/corsConfig
 */

const cors = require('cors');

// ──────────────────────────────────────────────────────────────
// CORS Options — customize these for your project
// ──────────────────────────────────────────────────────────────

const allowedOrigins = process.env.CORS_ORIGINS
    ? process.env.CORS_ORIGINS.split(',')
    : ['http://localhost:3000', 'http://localhost:5173'];

const corsOptions = {
    /**
     * Dynamic origin validation.
     * In production, restrict to your known domains.
     */
    origin: (origin, callback) => {
        // Allow requests with no origin (mobile apps, curl, etc.)
        if (!origin) return callback(null, true);

        if (allowedOrigins.includes(origin)) {
            callback(null, true);
        } else {
            callback(new Error(`Origin ${origin} not allowed by CORS`));
        }
    },

    /** Allowed HTTP methods */
    methods: ['GET', 'POST', 'PUT', 'PATCH', 'DELETE', 'OPTIONS'],

    /** Allowed headers */
    allowedHeaders: [
        'Content-Type',
        'Authorization',
        'X-Requested-With',
        'Accept',
        'Origin',
    ],

    /** Headers exposed to the browser */
    exposedHeaders: ['X-Total-Count', 'X-Request-Id'],

    /** Allow cookies / authorization headers */
    credentials: true,

    /** Cache preflight response for 24 hours */
    maxAge: 86400,
};

const corsMiddleware = cors(corsOptions);

module.exports = { corsMiddleware, corsOptions };
