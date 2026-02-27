using Microsoft.AspNetCore.Builder;
using Microsoft.Extensions.DependencyInjection;

namespace ForgeApp.Extensions;

/// <summary>
/// CORS Configuration Extension Methods.
/// 
/// Configures Cross-Origin Resource Sharing (CORS) for your ASP.NET Core app.
/// Customize the allowed origins, methods, and headers below.
/// 
/// Usage in Program.cs:
///   builder.Services.AddCorsConfiguration();
///   // ... after builder.Build()
///   app.UseCorsConfiguration();
/// </summary>
public static class CorsConfiguration
{
    public const string PolicyName = "ForgePolicy";

    /// <summary>
    /// Adds CORS services with the configured policy.
    /// </summary>
    public static IServiceCollection AddCorsConfiguration(this IServiceCollection services)
    {
        services.AddCors(options =>
        {
            options.AddPolicy(PolicyName, policy =>
            {
                // Read allowed origins from environment variable or use defaults
                var origins = Environment.GetEnvironmentVariable("CORS_ORIGINS");
                var allowedOrigins = !string.IsNullOrEmpty(origins)
                    ? origins.Split(',', StringSplitOptions.RemoveEmptyEntries)
                    : new[] { "http://localhost:3000", "http://localhost:5173" };

                policy.WithOrigins(allowedOrigins)
                      .AllowAnyMethod()
                      .AllowAnyHeader()
                      .AllowCredentials()
                      .WithExposedHeaders("X-Total-Count", "X-Request-Id")
                      .SetPreflightMaxAge(TimeSpan.FromHours(24));
            });
        });

        return services;
    }

    /// <summary>
    /// Applies the CORS middleware with the configured policy.
    /// Call this BEFORE UseAuthorization() in the pipeline.
    /// </summary>
    public static IApplicationBuilder UseCorsConfiguration(this IApplicationBuilder app)
    {
        return app.UseCors(PolicyName);
    }
}
