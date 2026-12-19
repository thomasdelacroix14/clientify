using Microsoft.AspNetCore.Mvc;
using clientify.src.model;
using clientify.src.service;
using System.Net.Http.Headers;


[ApiController]
[Route("api/[controller]")]
public class ProduitController : ControllerBase{
    private readonly ProduitService productService = new ProduitService();

    [HttpGet("get")]
    public ActionResult GetAllProducts(){
        var products = productService.FindAll();
        if (products == null)
        {
           return NoContent(); 
        }
        return Ok(products);
    }

    [HttpPost("create")]
    public ActionResult<Produit> CreateProduct(Produit product){
        var new_product = productService.CreateProduct(product);
        return Ok(new_product);
    }

    [HttpDelete("delete/{id}")]
    public ActionResult DeleteProductById(long id){
        productService.DeleteById(id);
        return NoContent();
    }

    [HttpPut("update")]
    public ActionResult<Produit> UpdateProduct(Produit product)
    {
        var update_product = productService.UpdateProduct(product);
        return Ok(update_product);
    }
}   