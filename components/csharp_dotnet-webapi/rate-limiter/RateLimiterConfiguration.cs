using System.Threading.RateLimiting;
using Microsoft.AspNetCore.Builder;
using Microsoft.AspNetCore.Http;
using Microsoft.AspNetCore.RateLimiting;
using Microsoft.Extensions.DependencyInjection;

namespace ForgeApp.Extensions;

/// <summary>
/// Rate Limiting Configuration Extension Methods.
/// 
/// Protects your API from abuse by limiting requests per IP.
/// Uses the built-in ASP.NET Core Rate Limiting middleware (.NET 7+).
/// 
/// Usage in Program.cs:
///   builder.Services.AddRateLimiterConfiguration();
///   // ... after builder.Build()
///   app.UseRateLimiter();
/// 
/// Apply to endpoints:
///   app.MapGet("/api/data", handler).RequireRateLimiting("api");
///   app.MapPost("/api/auth/login", handler).RequireRateLimiting("auth");
/// </summary>
public static class RateLimiterConfiguration
{
    /// <summary>
    /// Adds rate limiting services with pre-configured policies.
    /// </summary>
    public static IServiceCollection AddRateLimiterConfiguration(this IServiceCollection services)
    {
        services.AddRateLimiter(options =>
        {
            // ── Global rejection handler ──
            options.OnRejected = async (context, cancellationToken) =>
            {
                context.HttpContext.Response.StatusCode = StatusCodes.Status429TooManyRequests;
                context.HttpContext.Response.ContentType = "application/json";

                var retryAfter = context.Lease.TryGetMetadata(MetadataName.RetryAfter, out var retry)
                    ? retry.TotalSeconds
                    : 60;

                context.HttpContext.Response.Headers.RetryAfter = retryAfter.ToString();

                await context.HttpContext.Response.WriteAsJsonAsync(new
                {
                    status = 429,
                    error = "Too Many Requests",
                    message = "You have exceeded the rate limit. Please try again later.",
                    retryAfterSeconds = retryAfter
                }, cancellationToken);
            };

            // ── General API policy: 100 requests per 15 minutes ──
            options.AddFixedWindowLimiter("api", opt =>
            {
                opt.PermitLimit = 100;
                opt.Window = TimeSpan.FromMinutes(15);
                opt.QueueProcessingOrder = QueueProcessingOrder.OldestFirst;
                opt.QueueLimit = 5;
            });

            // ── Strict Auth policy: 10 requests per 15 minutes ──
            options.AddFixedWindowLimiter("auth", opt =>
            {
                opt.PermitLimit = 10;
                opt.Window = TimeSpan.FromMinutes(15);
                opt.QueueProcessingOrder = QueueProcessingOrder.OldestFirst;
                opt.QueueLimit = 2;
            });

            // ── Sliding window policy for search/heavy endpoints ──
            options.AddSlidingWindowLimiter("search", opt =>
            {
                opt.PermitLimit = 30;
                opt.Window = TimeSpan.FromMinutes(1);
                opt.SegmentsPerWindow = 6;
                opt.QueueProcessingOrder = QueueProcessingOrder.OldestFirst;
                opt.QueueLimit = 3;
            });
        });

        return services;
    }
}
