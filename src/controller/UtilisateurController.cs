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

    [HttpDelete("{id}")]
    public IActionResult DeleteUserById(long id)
    {
        utilisateurService.DeleteUserById(id);
        return NoContent();
    }
}