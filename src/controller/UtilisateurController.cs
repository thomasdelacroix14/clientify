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
    public ActionResult<Utilisateur> Login(Utilisateur user)
    {
        var login_user = utilisateurService.Login(user);
        return Ok(login_user);
    }

    [HttpDelete("{id}")]
    public IActionResult DeleteUserById(long id)
    {
        utilisateurService.DeleteUserById(id);
        return NoContent();
    }
}