[ApiController]
[Route("api/[controller]")]
public class UtilisateurController : ControllerBase
{
    private readonly UtilisateurService utilisateurService = new UtilisateurService();

    [HttpPost("create")]
    public ActionResult<Utilisateur> CreateUser([FromBody] Utilisateur user)
    {
       var new_user =  utilisateurService.Save(user);
       return Ok(new_user);
    }

    [HttpDelete("{id}")]
    public IActionResult DeleteUserById(long id)
    {
        utilisateurService.Delete(id);
        return NoContent();
    }
}