# ListCloudPhoneModels

This API is used to query cloud phone flavors.

- Service: CPH (CPH)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cloud-phone/phone-models`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Specifies the number of resources returned on each page. The value ranges from **1** to **100** (default). Generally, this parameter is set to **10**, **20**, or **50**.
  --offset
    optional    integer    query    If the offset is **0** (default value) or an integer greater than 0, all resources after the offset will be queried.
  --status
    optional    integer    query    Specifies the status of a flavor.
    - **0**: offline
    - **1**: available
    If this parameter is not specified, flavors in all states will be queried.
```

## Examples

```bash
hcloud CPH ListCloudPhoneModels --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the unique request ID.
  phone_models.[N].server_model_name
    string    Specifies the flavor of the cloud phone server. The flavor can contain a maximum of 64 bytes.
  phone_models.[N].phone_model_name
    string    Specifies the cloud phone flavor. The value can contain a maximum of 64 bytes.
  phone_models.[N].status
    integer    Flavor status. Options:
    - 1: normal
    - 0: offline
    A flavor that has been taken offline cannot be used to purchase a cloud phone server.
  phone_models.[N].cpu
    integer    Number of vCPUs
  phone_models.[N].memory
    integer    Specifies the memory size in MB.
  phone_models.[N].disk
    integer    Specifies the storage size in GB.
  phone_models.[N].resolution
    string    Specifies the cloud phone resolution, which can contain a maximum of 16 bytes.
  phone_models.[N].extend_spec
    string    Specifies the cloud phone extended configuration, which can contain a maximum of 512 bytes.
  phone_models.[N].spec_code
    string    Specifies the flavor name. The value can contain a maximum of 64 bytes.
  phone_models.[N].phone_capacity
    integer    Specifies the number of cloud phones of the current flavor.
  phone_models.[N].image_label
    string    Specifies the image type. Only the following types are supported:
    - **qemu_phone**
    - **cloud_phone**
    - **cloud_phone_1620**
    - **cloud_game**
    - **cloud_game_1620**
  phone_models.[N].product_type
    integer    Product type.
    - 0: cloud phone
    - 1: cloud mobile game
  phone_models.[N].phone_model_version
    integer    Specification version:
    - 0: specification 1.0
    - 1: Specification 2.0
  phone_models.[N].dpi
    integer    Number of points per inch.
  phone_models.[N].fps
    string    Rendering frame rate.
  phone_models.[N].volume_mode
    integer    Specifies whether the physical disk of the cloud phone is independent.
    - **0**: not independent
    - **1**: independent
  phone_models.[N].render_fps
    integer    Specifies the rendering frame rate.
  phone_models.[N].stream_fps
    integer    Specifies the outbound stream frame rate.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "phone_models": [
    {
      "cpu": 2,
      "disk": 32,
      "extend_spec": "{\"eip_count\": 1, \"vip_count\":1, \"emulator_type\":0, \"bms_image_id\":\"72460777-7fcb-4cae-8bb5-62d93be86bd7\",\"core_bind_strategy\":\"lxc_qemu_common_hosted_c60\", \"sd_disk\": 1}",
      "image_label": "qemu_phone",
      "memory": 3072,
      "phone_capacity": 60,
      "phone_model_name": "rx1.cp.c60.d32.e1v1.qemu",
      "product_type": 0,
      "render_fps": 60,
      "resolution": "540x960",
      "server_model_name": "physical.rx1.xlarge",
      "spec_code": "rx1.cp.c60.d32.e1v1.qemu",
      "status": 1,
      "stream_fps": 60
    },
    {
      "cpu": 2,
      "disk": 10,
      "extend_spec": "{\"eip_count\": 1, \"vip_count\":1, \"emulator_type\":1,\"thinpool_size_g\":70, \"sharepool_size_g\":650,\"max_share_disk_size_g\":50,\"encode_server_spec\": {\"cpu\": 2,\"memory\": 14448,\"disk\": 10,\"image_id\":\"coderserver_v2.5\", \"port_num\":0},\"core_bind_strategy\":\"common_hosted_c60\"}",
      "image_label": "cloud_phone",
      "memory": 3584,
      "phone_capacity": 60,
      "phone_model_name": "rx1.cp.c60.d10.e1v1",
      "product_type": 0,
      "render_fps": 60,
      "resolution": "720x1280",
      "server_model_name": "physical.rx1.xlarge",
      "spec_code": "rx1.cp.c60.d10.e1v1",
      "status": 1,
      "stream_fps": 60
    }
  ],
  "request_id": "e0dd77cb688743468599487ca2a1c738"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
