using Microsoft.AspNetCore.Mvc;
using clientify.src.model;
using clientify.src.service;

[ApiController]
[Route("api/[controller]")]
public class UtilisateurController : ControllerBase
{
    private readonly UtilisateurService utilisateurService = new UtilisateurService();

    [HttpPost("create")]
    public ActionResult<Utilisateur> CreateUser(Utilisateur user)
    {
        var new_user =  utilisateurService.CreateUser(user);
        return Ok(new_user);
    }

    [HttpPost("login")]
    public async Task<ActionResult<Utilisateur>> Login(Utilisateur user)
    {
        var login_user = await utilisateurService.Login(user);
        if (login_user == null)
    {
        return Unauthorized(new { message = "Identifiants invalides" });
    }

        return Ok(login_user);
    }

    [HttpGet("get")]
    public async Task<ActionResult<Utilisateur>> GetUtilisateur([FromQuery] string email)
    {
        var user_info = await utilisateurService.GetUtilisateur(email);
        if (user_info == null)
        {
            return NotFound();
        }
        return Ok(user_info);
    }

    [HttpDelete("{id}")]
    public IActionResult DeleteUserById(long id)
    {
        utilisateurService.DeleteUserById(id);
        return NoContent();
    }

    [HttpPatch("update")]
    public ActionResult<Utilisateur> UpdatePasswordForgotten(Utilisateur user)
    {
        var update_password = utilisateurService.UpdatePasswordForgotten(user);
        return Ok(update_password);
    }
}