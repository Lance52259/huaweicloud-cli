# ListCloudPhones

This API is used to query cloud phones by page. The cloud phones are sorted by creation time in descending order. You can specify **offset** and **limit**. If no cloud phone is found, an empty list will be returned.

- Service: CPH (CPH)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cloud-phone/phones`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Specifies the number of returned records on each page. Value range: 1 to 200 (default value: **100**). Generally, this parameter is set to **10**, **20**, or **50**.
  --offset
    optional    integer    query    If the offset is **0** (default value) or an integer greater than 0, all resources after the offset will be queried.
  --phone_name
    optional    string    query    Specifies the cloud phone name. Fuzzy query is supported.
  --server_id
    optional    string    query    Specifies the unique identifier of the cloud phone server.
  --status
    optional    integer    query    Specifies the cloud phone status.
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
  --type
    optional    integer    query    Cloud phone type.
    - 0: common cloud phone
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CPH ListCloudPhones --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPH ListCloudPhones --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "phone_name": "value",
    "server_id": "value",
    "status": 1,
    "type": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CPH ListCloudPhones --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  phones.[N].phone_name
    string    Specifies the cloud phone name, which can contain a maximum of 65 bytes.
  phones.[N].server_id
    string    Specifies the cloud phone server ID, which can contain a maximum of 32 bytes.
  phones.[N].phone_id
    string    Specifies the unique identifier of the cloud phone. The value can contain a maximum of 32 bytes.
  phones.[N].phone_model_name
    string    Specifies the cloud phone flavor. The value can contain a maximum of 64 bytes.
  phones.[N].image_id
    string    Specifies the cloud phone image ID, which can contain a maximum of 32 bytes.
  phones.[N].image_version
    string    Specifies the image version.
  phones.[N].vnc_enable
    string    Specifies whether to enable the VNC service on the cloud phone.
              - **true**: enable
    - **false**: disable
  phones.[N].status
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
  phones.[N].type
    integer    Cloud phone type.
    - 0: common cloud phone
    - 1: trial cloud phone
  phones.[N].imei
    string    Specifies the International Mobile Equipment Identity (IMEI) of the cloud phone.
  phones.[N].traffic_type
    string    Specifies the cloud phone route type.
    - **direct**: default route
    - **routing**: Traffic is routed to the encoding container.
  phones.[N].volume_mode
    integer    Specifies whether the cloud phone disk is independent.
    - **0**: not independent
    - **1**: independent
  phones.[N].availability_zone
    string    AZ where the cloud phone server is located. [For example, the name for AZ 1 in the CN East-Shanghai1 region is **cn-east-3a**.](tag:hws,hws_hk,cmcc,ctc)
  phones.[N].metadata.order_id
    string    Specifies the order ID. The value can contain a maximum of 64 bytes.
  phones.[N].metadata.product_id
    string    Specifies the product ID, which can contain a maximum of 64 bytes.
  phones.[N].has_encrypt
    boolean    Specifies whether file-level encryption is enabled on the cloud phone.
  phones.[N].create_time
    string    Creation Time,
    The time format is UTC.
  phones.[N].update_time
    string    Update Time,
    The time format is UTC.
  request_id
    string    Specifies the unique request ID.
  count
    integer    Specifies the total number of cloud phones.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "phones": [
    {
      "availability_zone": "xxxxxx",
      "create_time": "2017-10-10T00:00:00Z",
      "image_id": "88b8449b896f3a4f0ad57222dd91909",
      "image_version": "AOSP 7.0",
      "imei": "869287243397729",
      "metadata": {
        "order_id": "CS1710111105S8IPB",
        "product_id": "00301-25217-0--0"
      },
      "phone_id": "1234567b8bab40ffb711234cb80d0234",
      "phone_model_name": "AOSP-1U4G15G-001",
      "phone_name": "mobile-0001",
      "server_id": "88b8449b896f3a4f0ad57222dd91909",
      "status": 2,
      "traffic_type": "direct",
      "type": 0,
      "update_time": "2018-10-10T00:00:00Z",
      "vnc_enable": "true",
      "volume_mode": 0
    }
  ],
  "request_id": "6a63a18b8bab40ffb71ebd9cb80d0085"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
