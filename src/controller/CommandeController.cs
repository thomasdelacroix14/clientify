using Microsoft.AspNetCore.Mvc;
using clientify.src.model;
using clientify.src.service;


[ApiController]
[Route("api/[controller]")]
public class CommandController : ControllerBase{
    private readonly CommandeService commandService = new CommandeService();
    public List<Commande> getAllCommands(){return;}

    [HttpPost("create")]
    public ActionResult<Commande> CreateCommand(Commande command){
        var new_command = commandService.CreateCommand(client);
        return Ok(new_command);
    }
}