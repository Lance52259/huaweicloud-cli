# UpdateCorp

This API is used to modify an enterprise. If a parameter is null or is not carried, the parameter is not modified.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `PUT /v1/usg/dcs/sp/corp/{{id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --id
    required    string    path    Enterprise ID.
  --adminInfo.country
    optional    string    body    Country or region that the mobile number belongs to. If the mobile number belongs to Chinese mainland, set this parameter to chinaPR. For details, see [[List of countries or regions that mobile numbers belong to](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)]
  --adminInfo.email
    optional    string    body    Email address.
  --adminInfo.name
    optional    string    body    Administrator name.
  --adminInfo.phone
    optional    string    body    Mobile number. The mobile number must contain the country or region code, for example, +86xxxxxxxx for a mobile number in Chinese mainland. The country parameter is mandatory when you enter the mobile number.
  --basicInfo.address
    optional    string    body    Address.
  --basicInfo.country
    optional    string    body    Country or region that the mobile number belongs to. If the mobile number belongs to Chinese mainland, set this parameter to chinaPR. For details, see [[List of countries or regions that mobile numbers belong to](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)]
  --basicInfo.description
    optional    string    body    Remarks.
  --basicInfo.email
    optional    string    body    Email address, in the format of ^$|^[\w-+]+(\.[\w-+]+)*@[\w-]+(\.[\w-]+)*(\.[\w-]{1,})$.
  --basicInfo.fax
    optional    string    body    Fax number, in the format of ^$|^[+]?[0-9]+$.
  --basicInfo.name
    optional    string    body    Enterprise name, in the format of^[^#%&'+;<>="'？?\\……/]*$.
  --basicInfo.phone
    optional    string    body    Mobile number. The mobile number must contain the country code, for example, a mobile number in Chinese mainland is +86xxxxxxxx. This parameter is combined with the country parameter. The mobile number is in the format of(^$|^[+]?[0-9]+$)
  --groupId
    optional    string    body    Media ingestion (including SBC and MCU) group ID, which can be obtained through the API [[Querying Resource Information as an SP Administrator](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_1537.html)]
  --propertyInfo.[N].propertyKey
    optional    string    body    Configuration item key.
    To enable local recording, set this parameter to enableClientRecord.
  --propertyInfo.[N].propertyValue
    optional    string    body    Configuration item value.
    To enable local recording, set this parameter to true.
```

## Examples

1. Run `hcloud Meeting UpdateCorp --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting UpdateCorp --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "adminInfo": {
      "country": "value",
      "email": "value",
      "name": "value",
      "phone": "value"
    },
    "basicInfo": {
      "address": "value",
      "country": "value",
      "description": "value",
      "email": "value",
      "fax": "value",
      "name": "value",
      "phone": "value"
    },
    "groupId": "value",
    "propertyInfo": [
      {
        "propertyKey": "value",
        "propertyValue": "value"
      }
    ]
  },
  "path": {
    "id": "value"
  }
}
```

```bash
hcloud Meeting UpdateCorp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
