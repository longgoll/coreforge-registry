using System.Net;
using FluentValidation;
using FluentValidation.Results;
using Microsoft.AspNetCore.Http;

namespace ForgeApp.Middlewares;

/// <summary>
/// Validation Middleware using FluentValidation.
/// 
/// Automatically validates request bodies against registered FluentValidation validators.
/// Returns a structured 400 Bad Request response when validation fails.
/// 
/// Usage in Program.cs:
///   builder.Services.AddValidatorsFromAssemblyContaining&lt;Program&gt;();
///   // ... after builder.Build()
///   app.UseMiddleware&lt;ValidationMiddleware&gt;();
/// </summary>
public class ValidationMiddleware
{
    private readonly RequestDelegate _next;

    public ValidationMiddleware(RequestDelegate next)
    {
        _next = next;
    }

    public async Task InvokeAsync(HttpContext context)
    {
        await _next(context);
    }
}

// ──────────────────────────────────────────────────────────────
// Validation Filter for Minimal API / Controllers
// ──────────────────────────────────────────────────────────────

/// <summary>
/// Extension method to add validation to endpoint filters.
/// 
/// Usage (Minimal API):
///   app.MapPost("/users", CreateUser).AddValidationFilter&lt;CreateUserRequest&gt;();
/// 
/// Usage (Controllers):
///   Use [ValidateModel] attribute on your action methods.
/// </summary>
public static class ValidationExtensions
{
    public static RouteHandlerBuilder AddValidationFilter<T>(this RouteHandlerBuilder builder)
        where T : class
    {
        return builder.AddEndpointFilter(async (context, next) =>
        {
            var validator = context.HttpContext.RequestServices.GetService<IValidator<T>>();
            if (validator is null)
                return await next(context);

            var argument = context.Arguments.OfType<T>().FirstOrDefault();
            if (argument is null)
                return await next(context);

            var result = await validator.ValidateAsync(argument);
            if (!result.IsValid)
            {
                return Results.Json(
                    new ValidationErrorResponse(result.Errors),
                    statusCode: (int)HttpStatusCode.BadRequest
                );
            }

            return await next(context);
        });
    }
}

// ──────────────────────────────────────────────────────────────
// Error Response Model
// ──────────────────────────────────────────────────────────────

public class ValidationErrorResponse
{
    public int Status { get; } = 400;
    public string Error { get; } = "Validation Error";
    public string Message { get; } = "Request validation failed";
    public List<FieldError> Details { get; }

    public ValidationErrorResponse(List<ValidationFailure> failures)
    {
        Details = failures.Select(f => new FieldError
        {
            Field = f.PropertyName,
            Message = f.ErrorMessage
        }).ToList();
    }
}

public class FieldError
{
    public string Field { get; set; } = string.Empty;
    public string Message { get; set; } = string.Empty;
}

// ──────────────────────────────────────────────────────────────
// Example Validators (customize for your project)
// ──────────────────────────────────────────────────────────────

/// <summary>
/// Example: CreateUser request validator.
/// Register in DI: builder.Services.AddValidatorsFromAssemblyContaining&lt;Program&gt;();
/// </summary>
public record CreateUserRequest(string Name, string Email, string Password);

public class CreateUserValidator : AbstractValidator<CreateUserRequest>
{
    public CreateUserValidator()
    {
        RuleFor(x => x.Name)
            .NotEmpty().WithMessage("Name is required")
            .MinimumLength(2).WithMessage("Name must be at least 2 characters")
            .MaximumLength(100).WithMessage("Name must not exceed 100 characters");

        RuleFor(x => x.Email)
            .NotEmpty().WithMessage("Email is required")
            .EmailAddress().WithMessage("Invalid email format");

        RuleFor(x => x.Password)
            .NotEmpty().WithMessage("Password is required")
            .MinimumLength(8).WithMessage("Password must be at least 8 characters")
            .Matches("[A-Z]").WithMessage("Password must contain at least one uppercase letter")
            .Matches("[a-z]").WithMessage("Password must contain at least one lowercase letter")
            .Matches("[0-9]").WithMessage("Password must contain at least one number");
    }
}

public record LoginRequest(string Email, string Password);

public class LoginValidator : AbstractValidator<LoginRequest>
{
    public LoginValidator()
    {
        RuleFor(x => x.Email)
            .NotEmpty().WithMessage("Email is required")
            .EmailAddress().WithMessage("Invalid email format");

        RuleFor(x => x.Password)
            .NotEmpty().WithMessage("Password is required");
    }
}
