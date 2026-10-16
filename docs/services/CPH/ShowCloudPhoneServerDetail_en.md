# ShowCloudPhoneServerDetail

This API is used to query the details of a cloud phone server based on the server ID.

- Service: CPH (CPH)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cloud-phone/servers/{{server_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Specifies the unique identifier of the cloud phone server.
```

## Examples

```bash
hcloud CPH ShowCloudPhoneServerDetail --cli-profile=profileName --project_id=value --server_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the unique request ID.
  server_name
    string    Cloud Phone Server Name,
    The value can contain a maximum of 65 characters, including only letters, digits, underscores (_), and hyphens (-).
  availability_zone
    string    AZ where the cloud phone server is located. [For example, the name for AZ 1 in the CN East-Shanghai1 region is **cn-east-3a**.](tag:hws,hws_hk,cmcc,ctc)
  server_id
    string    Specifies the unique identifier of the cloud phone server. The identifier can contain a maximum of 32 bytes.
  server_model_name
    string    Specifies the flavor of the cloud phone server. The flavor can contain a maximum of 64 bytes.
  phone_model_name
    string    Specifies the cloud phone flavor. The value can contain a maximum of 64 bytes.
  keypair_name
    string    Specifies the name of the key pair used to connect to a cloud phone. The name can contain a maximum of 64 bytes.
  status
    integer    Specifies the ECS status.
    - 0, 1, 3, 4: creating
    - 2: abnormal
    - 5: normal
    - 8: frozen
    - 10: powered off
    - 11: powering off
    - 12: Failed to shut down the VM.
    - 13: being started
  vpc_id
    string    Specifies the ID of the VPC to which the cloud phone server belongs. If network_version is set to v1, this parameter indicates the VPC ID of the resource tenant to which the cloud phone server belongs. If network_version is set to v2, this parameter indicates the VPC ID specified by the tenant during server creation.
  cidr
    string    Specifies the network segment of the VPC to which the cloud phone server belongs. If network_version is set to v1, this parameter indicates the VPC CIDR of the resource tenant to which the cloud phone server belongs. If network_version is set to v2, this parameter indicates the VPC CIDR of the VPC specified by the tenant during server creation.
  vpc_cidr
    string    Specifies the network segment of the VPC to which the cloud phone server belongs. If network_version is set to v1, this parameter indicates the VPC CIDR of the resource tenant to which the cloud phone server belongs. If network_version is set to v2, this parameter indicates the VPC CIDR of the VPC specified by the tenant during server creation.
  subnet_id
    string    Specifies the ID of the subnet to which the cloud phone server belongs. If network_version is set to v2, this parameter indicates the subnet ID specified when a tenant creates a server. If network_version is set to v1, this parameter indicates the subnet ID of the resource tenant to which the cloud phone server belongs.
  subnet_cidr
    string    Specifies the network segment of the subnet to which the cloud phone server belongs. If network_version is set to v2, this parameter indicates the CIDR of the subnet specified when a tenant creates a server. If network_version is set to v1, this parameter indicates the CIDR of the subnet of the resource tenant to which the cloud phone server belongs.
  resource_project_id
    string    Specifies the project ID of the cloud phone server. This parameter is used to create VPC peering connections for servers that use system-defined networks. It is not the project ID of the tenant.
  metadata.charging_mode
    integer    Billing mode.
    [- **0**: yearly/monthly] (tag:hws,hws_hk,cmcc,ctc)
  metadata.product_id
    string    Specifies the product ID, which can contain a maximum of 64 characters.
  metadata.order_id
    string    Specifies the order ID, which can contain a maximum of 64 characters.
  addresses.[N].intranet_ip
    string    (Expired) Specifies the private IP address of the cloud phone server.
  addresses.[N].access_ip
    string    (Expired) Specifies the public IP address of the cloud phone server.
  addresses.[N].server_ip
    string    (New) Specifies the private IP address of the cloud phone server.
  addresses.[N].public_ip
    string    (New) Specifies the public IP address of the cloud phone server.
  band_widths.[N].band_width_name
    string    Specifies the bandwidth name of the cloud phone server.
  band_widths.[N].band_width_id
    string    Specifies the unique identifier of the bandwidth used by the cloud phone server.
  band_widths.[N].band_width_size
    integer    Specifies the bandwidth size of the cloud phone server.
  band_widths.[N].band_width_charge_mode
    integer    Specifies the billing mode of the cloud phone server bandwidth.
    
    - 0: bandwidth (charged by bandwidth)
    
    - 1: traffic (charged by traffic)
  band_widths.[N].band_width_share_type
    integer    Specifies the bandwidth type of the cloud phone server.
    
    - 0: per, exclusive bandwidth
    - 1: whole, shared bandwidth
  band_widths.[N].create_time
    string    Time when the bandwidth is created,
    
    The UTC time is in YYYY-MM-DDTHH:MM:SSZ format.
  band_widths.[N].update_time
    string    Bandwidth Update Time,
    
    The UTC time is in YYYY-MM-DDTHH:MM:SSZ format.
  volumes.[N].volume_name
    string    Specifies the disk name of the cloud phone server.
  volumes.[N].volume_id
    string    Specifies the unique identifier of the cloud phone server disk.
  volumes.[N].volume_size
    integer    Specifies the disk size of the cloud phone server, in GB.
  volumes.[N].volume_type
    string    Specifies the disk type of the cloud phone server.
  volumes.[N].create_time
    string    Time when the hard disk is created,
    
    The UTC time is in YYYY-MM-DDTHH:MM:SSZ format.
  volumes.[N].update_time
    string    Hard Disk Update Time,
    
    The UTC time is in YYYY-MM-DDTHH:MM:SSZ format.
  share_volume_info.volume_type
    string    Specifies the type of the shared storage disk.
  share_volume_info.size
    integer    Size of the shared storage, in GB.
  share_volume_info.version
    integer    Shared storage version:
    - 0: shared storage 1.0
    - 1: shared storage 2.0
  network_version
    string    Specifies whether the cloud phone server is a user-defined network. v1: cloud phone server on a non-user-defined network. v2: cloud phone server on a user-defined network. Data can be filtered by network version.
  enterprise_project_id
    string    Specifies the ID of the enterprise project to which the cloud phone server belongs.
  security_groups.[N]
    array<string>    Specifies the security group bound to the extension NIC of the server.
    Indicates the server of the system-defined network. An empty list is returned for this field.
  create_time
    string    Creation Time,
    The UTC time is in YYYY-MM-DDTHH:MM:SSZ format.
  update_time
    string    Update Time,
    The UTC time is in YYYY-MM-DDTHH:MM:SSZ format.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "addresses": [
    {
      "access_ip": "10.246.xxx.xxx",
      "intranet_ip": "172.31.22.245",
      "public_ip": "10.246.xxx.xxx",
      "server_ip": "172.31.22.245"
    }
  ],
  "availability_zone": "xxxxxx",
  "cidr": "172.31.0.0/16",
  "create_time": "2020-01-01T00:00:00Z",
  "keypair_name": "KeyPair-1230",
  "metadata": {
    "order_id": "CS2007271727F9XJE",
    "product_id": "OFFI451249149551403012"
  },
  "network_version": "v1",
  "phone_model_name": "kg1.cg.c40.d30SSD.e1v1.old",
  "request_id": "91d5bf46a817466daa25fc5824ab9717",
  "resource_project_id": "06a5b529fa80d28b2f53c014024bed44",
  "security_groups": [],
  "server_id": "6edb89150bc742aa81fc8ac4ff047297",
  "server_model_name": "physical.kg1.4xlarge.cg",
  "server_name": "cph-418540-1620-40-old-1",
  "status": 5,
  "subnet_cidr": "172.31.0.0/16",
  "subnet_id": "5784d2fe-fefd-42f0-a7f1-e88454d8bc0f",
  "update_time": "2020-01-01T00:00:00Z",
  "vpc_cidr": "172.31.0.0/16",
  "vpc_id": "12021c68-730f-41fa-9884-11c616f4c9ad"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
