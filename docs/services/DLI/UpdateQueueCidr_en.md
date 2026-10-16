# UpdateQueueCidr

This API is used to modify the CIDR block of the queues using the yearly/monthly packages. If the queue whose CIDR block is to be modified has jobs that are being submitted or running, or the queue has been bound to enhanced datasource connections, the CIDR block cannot be modified.

- Service: DLI (DLI)
- API Version: v1
- Request: `PUT /v1.0/{{project_id}}/queues/{{queue_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --queue_name
    required    string    path    Name of a queue to be deleted.
  --cidr_in_vpc
    optional    string    body    VPC CIDR block of the queue. 
    
    CIDR range supported by queues with different CU specifications: 
    
     - 4cu: 
    
     10.0.0.0/8 to 10.255.255.192/26 
    
     172.16.0.0/12 to 172.31.255.192/26 
    
     192.168.0.0/16 to 192.168.255.192/26 
    
     - 16cu: 
    
     10.0.0.0/8 ~ 10.255.255.0/24 
    
     172.16.0.0/12 ~ 172.31.255.0/24 
    
     192.168.0.0/16 ~ 192.168.255.0/24 
    
     - 64cu: 
    
     10.0.0.0/8 ~ 10.255.252.0/22 
    
     172.16.0.0/12 ~ 172.31.252.0/22 
    
     192.168.0.0/16 ~ 192.168.252.0/22 
    
     - 128cu: 
    
     10.0.0.0/8 ~ 10.255.252.0/21 
    
     172.16.0.0/12 ~ 172.31.252.0/21 
    
     192.168.0.0/16 ~ 192.168.252.0/21
```

## Examples

```bash
hcloud DLI UpdateQueueCidr --cli-profile=profileName --project_id=value --queue_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    boolean    Whether the request is executed. Value true indicates that the request is successfully executed.
  message
    string    System prompt. If execution succeeds, the message may be left blank.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "message": "string"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
