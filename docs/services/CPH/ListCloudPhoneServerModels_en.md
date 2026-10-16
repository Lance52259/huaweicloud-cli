# ListCloudPhoneServerModels

This API is used to query flavors of cloud phone servers.

- Service: CPH (CPH)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cloud-phone/server-models`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --product_type
    optional    integer    query    Product type.
    - 0: cloud phone
    - 1: cloud mobile game
```

## Examples

```bash
hcloud CPH ListCloudPhoneServerModels --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the request ID, which is unique.
  server_models.[N].server_model_name
    string    Specifies the flavor of the cloud phone server. The flavor can contain a maximum of 64 bytes.
  server_models.[N].server_type
    string    Specifies the model of the Cloud Phone server, for example, Hi1616. The value can contain a maximum of 32 bytes.
  server_models.[N].cpu
    integer    Specifies the number of CPU cores of the cloud phone server.
  server_models.[N].memory
    integer    Specifies the memory size (GB) of the cloud phone server.
  server_models.[N].extend_spec.cpu
    string    Specifies the CPU type of the cloud phone server.
  server_models.[N].extend_spec.memory
    string    Specifies the memory type of the cloud phone server.
  server_models.[N].extend_spec.disk
    string    Specifies the disk type of the cloud phone server.
  server_models.[N].extend_spec.network_interface
    string    Specifies the network type of the cloud phone server.
  server_models.[N].extend_spec.gpu
    string    Specifies the GPU type of the cloud phone server.
  server_models.[N].extend_spec.bms_flavor
    string    Specifies the Bare Metal Server (BMS) flavor of the cloud phone server.
  server_models.[N].extend_spec.gpu_count
    integer    Specifies the GPU quantity of the cloud phone server.
  server_models.[N].extend_spec.numa_count
    integer    Specifies the non-uniform memory access (NUMA) quantity of the cloud phone server.
  server_models.[N].extend_spec.os_volume.size
    integer    Specifies the size of the system disk.
  server_models.[N].extend_spec.os_volume.volume_type
    string    Specifies the type of the system disk.
  server_models.[N].disk_max_num
    integer    Specifies the maximum number of disks that can be attached to the cloud phone server. **0** indicates that the cloud phone server uses local disks.
  server_models.[N].product_type
    integer    Product type.
    - 0: cloud phone
    - 1: cloud mobile game
  server_models.[N].free_size
    integer    Free disk quota of the server, in GB.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "4d4aefaa7b1d4a2bb5637e9d5631342f",
  "server_models": [
    {
      "cpu": 64,
      "extend_spec": {
        "bms_flavor": "physical.rg1.xlarge.cph.ondemand",
        "cpu": "Hi1616(2*32Core*2.4GHz)",
        "disk": "2*1.2T SAS + 800G SSD",
        "gpu": "3*WX5100",
        "gpu_count": 3,
        "memory": "DDR4 RAM",
        "network_interface": "2 x 2*10GE",
        "numa_count": 4
      },
      "free_size": 0,
      "memory": 256,
      "product_type": 0,
      "server_model_name": "physical.rx1.xlarge",
      "server_type": "Hi1616"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
