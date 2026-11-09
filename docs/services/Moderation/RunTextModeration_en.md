# RunTextModeration

This API is used to check whether the uploaded text contains pornography-related and politically sensitive words.

- Service: Moderation (Moderation)
- API Version: v3
- Request: `POST /v3/{{project_id}}/moderation/text`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --data.text
    required    string    body    Text to be detected. The text is encoded using UTF-8. A maximum of 10,000 characters are allowed. If the text contains more than 10,000 characters, only the first 10,000 characters are detected.
  --biz_type
    optional    string    body    User-defined audit policy name, which can be configured on the console. If biz_type is transferred in the request parameter, biz_type is preferred. If biz_type is not transferred, event_type is mandatory.
  --categories.[N]
    optional    array<string>    body    Text moderation scenarios. The options are as follows:
      - **terrorism**: terrorism-related information
      - **porn**: pornographic information
      - **ban**: contraband
      - **abuse**: abuse
      - **ad**: advertisements
      - **politics**: political information
      If this parameter is set to null, text will be moderated based on all the preceding scenarios by fault.
  --data.language
    optional    string    body    Text languages supported for detection
  --event_type
    optional    string    body    Event type.The options are as follows:
    
      - **nickname**: nickname
    
      - **title**: title
    
      - **article**: post
    
      - **comment**: comments
    
      - **barrage**: on-screen comments
    
      - **search**: search bar
    
      - **profile**: personal introduction
  --glossary_names.[N]
    optional    array<string>    body    User-defined blocklist word library list used during detection. For details about how to create and use a user-defined blocklist word library, see Configuring a Blocklist Word Library.(https://support.huaweicloud.com/api-moderation/moderation_03_0097.html)。
  --white_glossary_names.[N]
    optional    array<string>    body    List of custom trustlisted thesaurus used during detection. For details about how to create and use a customized white word dictionary, see Configuring and Defining a Trust List Word Dictionary.(https://support.huaweicloud.com/api-moderation/moderation_03_0097.html)。
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Moderation RunTextModeration --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Moderation RunTextModeration --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "biz_type": "my_custom_type",
    "categories": [
      {}
    ],
    "data": {
      "language": "zh",
      "text": "asdfasdfasdf"
    },
    "event_type": "comment",
    "glossary_names": [
      {}
    ],
    "white_glossary_names": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Moderation RunTextModeration --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Unique ID of the request, which is used for troubleshooting. You are advised to save the ID.
  result.suggestion
    string    Text detection result
    
    - **block**: The text contains sensitive information and fails to pass the check.
    
    - **pass**: The text does not contain sensitive information and passes the check.
    
    - **review**: A manual review is required.
  result.label
    string    Label of the detection result.
    
    The following labels are supported,
    
      - **politics**: political information
    
      - **terrorism**: terrorism-related information
    
      - **porn**: pornographic information
    
      - **ban**: contraband
    
      - **abuse**: abuse
    
      - **ad**: advertisements
    
      - **ad_law**: ad laws
    
      - **meaningless**: meaningless information
    
      - **customized**: hit keywords in the custom dictionary
  result.details.[N].suggestion
    string    Text detection result
    
    - **block**: The text contains sensitive information and fails to pass the check.
    
    - **pass**: The text does not contain sensitive information and passes the check.
    
    - **review**: A manual review is required.
  result.details.[N].label
    string    Label of the detection result.
    
      The following labels are supported,
      
      - **politics**: political information
      
      - **terrorism**: terrorism-related information
      
      - **porn**: pornographic information
      
      - **ban**: contraband
      
      - **abuse**: abuse
      
      - **ad**: advertisements
      
      - **ad_law**: ad laws
      
      - **meaningless**: meaningless information
      
      - **customized**: hit keywords in the custom dictionary
  result.details.[N].confidence
    number    Confidence. The value ranges from 0 to 1. A larger value indicates a higher confidence.
  result.details.[N].segments.[N].segment
    string    Hit risk segment.
  result.details.[N].segments.[N].glossary_name
    string    Name of the hit custom word dictionary.
    
    This field is returned only when a custom word dictionary is hit.
  result.details.[N].segments.[N].position.[N]
    array<integer>    Position of the hit risky segment in the text. The position starts from **0**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "58e7d9c7-3456-4ba1-80df-6f25506bc4df",
  "result": {
    "details": [
      {
        "confidence": 1,
        "label": "customized",
        "segments": [
          {
            "glossary_name": "zzz",
            "segment": "xxx"
          }
        ],
        "suggestion": "block"
      }
    ],
    "label": "customized",
    "suggestion": "block"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "AIS.0011",
  "error_msg": "Lack the request parameter, or the request parameter is empty."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
