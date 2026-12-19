using Microsoft.AspNetCore.Mvc;
using clientify.src.model;
using clientify.src.service;
using System.Threading.Tasks.Dataflow;


[ApiController]
[Route("api/[controller]")]
public class CommandeController : ControllerBase{
    private readonly CommandeService commandService = new CommandeService();

    [HttpGet("get")]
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
        var new_command = commandService.CreateCommand(command);
        return Ok(new_command);
    }

    [HttpDelete("delete/{id}")]
    public ActionResult DeleteCommandById(long id){
        commandService.DeleteById(id);
        return NoContent();
    }
}