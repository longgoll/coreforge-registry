/**
 * Request Validation Middleware
 * 
 * Provides reusable validation middleware using Joi schemas.
 * Validates request body, query params, and URL params.
 * 
 * Usage:
 *   const { validate, schemas } = require('./middlewares/validator');
 * 
 *   // Use built-in schemas:
 *   router.post('/users', validate(schemas.createUser), handler);
 * 
 *   // Or create your own:
 *   const mySchema = Joi.object({ name: Joi.string().required() });
 *   router.post('/items', validate(mySchema), handler);
 * 
 * @module middlewares/validator
 */

const Joi = require('joi');

// ──────────────────────────────────────────────────────────────
// Validation Middleware Factory
// ──────────────────────────────────────────────────────────────

/**
 * Creates an Express middleware that validates the request against a Joi schema.
 * 
 * @param {Joi.ObjectSchema} schema - Joi validation schema
 * @param {'body' | 'query' | 'params'} source - Which part of the request to validate
 * @returns {Function} Express middleware
 */
const validate = (schema, source = 'body') => {
    return (req, res, next) => {
        const data = req[source];

        const { error, value } = schema.validate(data, {
            abortEarly: false,     // Return ALL errors, not just the first one
            stripUnknown: true,    // Remove unknown fields
            allowUnknown: false,   // Reject unknown fields
        });

        if (error) {
            const errors = error.details.map((detail) => ({
                field: detail.path.join('.'),
                message: detail.message.replace(/"/g, ''),
            }));

            return res.status(400).json({
                status: 400,
                error: 'Validation Error',
                message: 'Request validation failed',
                details: errors,
            });
        }

        // Replace request data with validated (and sanitized) data
        req[source] = value;
        next();
    };
};

// ──────────────────────────────────────────────────────────────
// Common Validation Schemas (customize for your project)
// ──────────────────────────────────────────────────────────────

const schemas = {
    /** Pagination query params */
    pagination: Joi.object({
        page: Joi.number().integer().min(1).default(1),
        limit: Joi.number().integer().min(1).max(100).default(20),
        sortBy: Joi.string().default('createdAt'),
        order: Joi.string().valid('asc', 'desc').default('desc'),
    }),

    /** MongoDB/UUID ID parameter */
    idParam: Joi.object({
        id: Joi.string().required()
            .pattern(/^[a-fA-F0-9]{24}$|^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/)
            .messages({ 'string.pattern.base': 'Invalid ID format' }),
    }),

    /** Example: Create user */
    createUser: Joi.object({
        name: Joi.string().trim().min(2).max(100).required(),
        email: Joi.string().email().lowercase().required(),
        password: Joi.string().min(8).max(128).required()
            .pattern(/^(?=.*[a-z])(?=.*[A-Z])(?=.*\d)/)
            .messages({ 'string.pattern.base': 'Password must contain uppercase, lowercase, and number' }),
    }),

    /** Example: Login */
    login: Joi.object({
        email: Joi.string().email().lowercase().required(),
        password: Joi.string().required(),
    }),
};

module.exports = { validate, schemas, Joi };
