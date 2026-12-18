using Microsoft.AspNetCore.Mvc;
using clientify.src.model;
using clientify.src.service;
using System.Threading.Tasks.Dataflow;


[ApiController]
[Route("api/[controller]")]
public class CommandController : ControllerBase{
    private readonly CommandeService commandService = new CommandeService();

    [httpGet("get")]
    public ActionResult getAllCommands()
    {
        var commands = commandService.FindAll();
        if (commands == null)
        {
           return NoContent(); 
        }
        return Ok(commands);
    }

    [HttpPost("create")]
    public ActionResult<Commande> CreateCommand(Commande command){
        var new_command = commandService.CreateCommand(client);
        return Ok(new_command);
    }
}