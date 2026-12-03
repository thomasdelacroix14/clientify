using Microsoft.AspNetCore.Identity;

namespace clientify.security;

public class PasswordEncoder
{
    private readonly PasswordHasher<object> _hasher = new PasswordHasher<object>();

    public string Encode(string password)
    {
        return _hasher.HashPassword(null, password);
    }

    public string Decode(string password){return null;}

    public bool Verify(string hashedPassword, string plainPassword)
    {
        var result = _hasher.VerifyHashedPassword(null, hashedPassword, plainPassword);
        return result == PasswordVerificationResult.Success;
    }
}