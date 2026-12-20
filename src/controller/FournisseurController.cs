using Microsoft.AspNetCore.Mvc;
using clientify.src.model;
using clientify.src.service;


[ApiController]
[Route("api/[controller]")]
public class FournisseurController : ControllerBase{
    private readonly FournisseurService fournisseurService = new FournisseurService();

    [HttpGet("get")]
    public ActionResult GetAllSuppliers(){
        var fournisseurs = fournisseurService.FindAll();
        if (fournisseurs == null)
        {
           return NoContent(); 
        }
        return Ok(fournisseurs);
    }

    [HttpPost("create")]
    public ActionResult<Fournisseur> CreateSupplier(Fournisseur fournisseur){
        var new_supplier = fournisseurService.CreateSupplier(fournisseur);
        return Ok(new_supplier);
    }

    [HttpDelete("delete/{id}")]
    public ActionResult DeleteSupplierById(long id){
        fournisseurService.DeleteById(id);
        return NoContent();
    }

    [HttpPut("update")]
    public ActionResult<Fournisseur> UpdateSupplier(Fournisseur fournisseur)
    {
        var update_supplier = fournisseurService.UpdateSupplier(fournisseur);
        return Ok(update_supplier);
    }
}   