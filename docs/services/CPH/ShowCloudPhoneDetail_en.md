# ShowCloudPhoneDetail

This API is used to query cloud phone details.

- Service: CPH (CPH)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cloud-phone/phones/{{phone_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --phone_id
    required    string    path    Specifies the cloud phone ID.
```

## Examples

```bash
hcloud CPH ShowCloudPhoneDetail --cli-profile=profileName --project_id=value --phone_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the unique identifier of the cloud phone. The value can contain a maximum of 32 bytes.
  phone_name
    string    Specifies the cloud phone name. The value can contain a maximum of 65 bytes.
  server_id
    string    Specifies the cloud phone server ID, which can contain a maximum of 32 bytes.
  phone_id
    string    Specifies the unique identifier of the cloud phone. The value can contain a maximum of 32 bytes.
  image_id
    string    Specifies the cloud phone image ID, which can contain a maximum of 32 bytes.
  image_version
    string    Specifies the image version.
  vnc_enable
    string    Whether to enable the VNC service on the cloud phone (expired)
              - **true**: enable
              - **false**: disable
  phone_model_name
    string    Specifies the cloud phone flavor. The value can contain a maximum of 64 bytes.
  status
    integer    Specifies the cloud phone status.
    - **1**: creating
    - **2**: running
    - **3**: resetting
    - **4**: restarting
    - **6**: frozen
    - **7**: stopping
    - **8**: stopped
    - **-5**: reset failed
    - **-6**: restart failed
    - **-7**: abnormal
    - **-8**: creation failed
    - **-9**: stop failed
  access_infos.[N].type
    string    Specifies the user-defined port type. The value can contain a maximum of 16 bytes.
  access_infos.[N].device_ip
    string    (Expired) Specifies the cloud phone IP address.
  access_infos.[N].phone_ip
    string    Specifies the cloud phone IP address.
  access_infos.[N].listen_port
    integer    Specifies the listening port of a program that is enabled in a cloud phone to provide services.
  access_infos.[N].access_ip
    string    (Expired) Specifies the IP address for accessing the cloud phone server.
  access_infos.[N].public_ip
    string    Specifies the public IP address of the cloud phone server. If non-public access is configured for the access port, an empty string is returned.
  access_infos.[N].intranet_ip
    string    (Expired) Specifies the private IP address of the cloud phone server.
  access_infos.[N].server_ip
    string    Specifies the private IP address of the cloud phone server.
  access_infos.[N].access_port
    integer    Specifies the access port of a program that is mapped to a port on the public network. The program is enabled in a cloud phone to provide services.
  access_infos.[N].phone_ipv6
    string    (New) Specifies the cloud phone IPv6 address.
  access_infos.[N].server_ipv6
    string    (New) Specifies the IPv6 address of the cloud phone server.
  property
    string    Specifies the cloud phone attribute character string. The value can contain a maximum of 2048 bytes.
  metadata.order_id
    string    Specifies the order ID. The value can contain a maximum of 64 bytes.
  metadata.product_id
    string    Specifies the product ID, which can contain a maximum of 64 bytes.
  phone_data_volume.volume_type
    string    Specifies the data disk type of the cloud phone.
  phone_data_volume.volume_size
    integer    Specifies the data disk size of the cloud phone.
  imei
    string    Specifies the cloud phone IMEI.
  type
    integer    Specifies the cloud phone type.
    - **0**: common cloud phone
  traffic_type
    string    Specifies the cloud phone route type.
    - **direct**: default route
    - **routing**: Traffic is routed to the encoding container.
  volume_mode
    integer    Specifies whether the physical disk of the cloud phone is independent.
    - **0**: not independent
    - **1**: independent
  availability_zone
    string    AZ where the cloud phone server is located. [For example, the name for AZ 1 in the CN East-Shanghai1 region is **cn-east-3a**.](tag:hws,hws_hk,cmcc,ctc)
  has_encrypt
    boolean    Specifies whether file-level encryption is enabled on the cloud phone.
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
  "access_infos": [
    {
      "access_ip": "213.32.43.210",
      "access_port": 14308,
      "device_ip": "10.237.0.61",
      "intranet_ip": "172.31.0.123",
      "listen_port": 38080,
      "phone_ip": "10.237.0.61",
      "phone_ipv6": "fd00::aed:3d",
      "public_ip": "213.32.43.210",
      "server_ip": "172.31.0.123",
      "server_ipv6": "2001:db8:a583:b62:e5ea:4a6b:de7b:f97d",
      "type": "server1"
    },
    {
      "access_ip": "213.32.43.210",
      "access_port": 14328,
      "device_ip": "10.237.0.61",
      "intranet_ip": "172.31.0.123",
      "listen_port": 38081,
      "phone_ip": "10.237.0.61",
      "phone_ipv6": "fd00::aed:3d",
      "public_ip": "213.32.43.210",
      "server_ip": "172.31.0.123",
      "server_ipv6": "2001:db8:a583:b62:e5ea:4a6b:de7b:f97d",
      "type": "server2"
    }
  ],
  "availability_zone": "xxxxxx",
  "create_time": "2017-10-10T00:00:00Z",
  "image_id": "88b8449b896f3a4f0ad57222dd91909",
  "image_version": "AOSP 7.0",
  "imei": 869287243397729,
  "metadata": {
    "order_id": "CS1710111105S8IPB",
    "product_id": "00301-25217-0--0"
  },
  "phone_data_volume": {
    "volume_size": 10,
    "volume_type": "GPSSD"
  },
  "phone_id": "1564567b8bab40f34711234cb80d8574",
  "phone_model_name": "aphs1.large.2.aosp",
  "phone_name": "mobile-0049",
  "property": "{\"sys.prop.writephonenum\":\"13666666666\",\"sys.prop.writeimsi\":\"460021624617113\",\"sys.prop.writewifissid\":\"test_wifi\"}",
  "request_id": "70bb40bef50e4a14b116a5a527fd7432",
  "server_id": "88b8449b896f3a4f0ad57222dd91909",
  "status": 2,
  "traffic_type": "direct",
  "type": 0,
  "update_time": "2018-11-12T00:00:00Z",
  "volume_mode": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
