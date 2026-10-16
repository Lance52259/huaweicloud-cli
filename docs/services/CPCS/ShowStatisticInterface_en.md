# ShowStatisticInterface

This API is used to obtain the API calling statistics of CPCS.

- Service: CPCS (CPCS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/dew/cpcs/interface/statistic`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --algorithm
    optional    string    query    Algorithm, which can be **sm2** or **rsa**.
  --algorithm_type
    optional    string    query    Algorithm type. **0**: SM series cryptographic algorithm; **1**: international cryptographic algorithm.
  --app_id
    optional    string    query    Application ID, which is left blank by default. All applications are queried by default.
  --certificate_type
    optional    string    query    Certificate type. **0**: root certificate; **1**: service certificate.
  --cluster_id
    optional    string    query    Cluster ID, which is left blank by default. By default, all clusters are queried.
  --filter
    optional    string    query    Statistical value. The default value is **min**, indicating the minimum value.
  --from
    optional    integer    query    Timestamp when the query starts, in ms. By default, the last three days are queried.
  --period
    optional    integer    query    Statistical period. The default value is **1**. A statistical period is 5 minutes.
  --server_type
    optional    string    query    Cryptographic service type.
  --to
    optional    integer    query    Timestamp when the query ends, in ms. By default, the query ends at the current time.
```

## Examples

1. Run `hcloud CPCS ShowStatisticInterface --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPCS ShowStatisticInterface --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "algorithm": "value",
    "algorithm_type": "value",
    "app_id": "value",
    "certificate_type": "value",
    "cluster_id": "value",
    "filter": "value",
    "from": 1,
    "period": 1,
    "server_type": "value",
    "to": 1
  }
}
```

```bash
hcloud CPCS ShowStatisticInterface --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  metric_name
    string    Resource name.
  metrics.[N].pkiDigestBusiStatistic
    number    Miscellaneous.
  metrics.[N].pkiDecryptBusiStatistic
    number    Decryption.
  metrics.[N].pkiGenerateKeyBusiStatistic
    number    Generate a key.
  metrics.[N].pkiVerifyBusiStatistic
    number    Number of seal verifications.
  metrics.[N].pkiEncryptBusiStatistic
    number    Encryption.
  metrics.[N].tsaVerifyBusiStatistic
    number    Verifications.
  metrics.[N].tsaParseBusiStatistic
    number    Resolutions.
  metrics.[N].svsVerifyBusiStatistic
    number    SVS signature verification.
  metrics.[N].pkiRandomBusiStatistic
    number    Generate a random number.
  metrics.[N].timestamp
    integer    Statistics time. The value is a UNIX timestamp, in ms.
  metrics.[N].svsCertBusiStatistic
    number    SVS certificate-related operations.
  metrics.[N].svsEncodeBusiStatistic
    number    SVS coding.
  metrics.[N].tsaApplyBusiStatistic
    number    Requests.
  metrics.[N].svsSignBusiStatistic
    number    SVS signature.
  metrics.[N].svsDecryptBusiStatistic
    number    SVS decryption.
  metrics.[N].kmsBusiStatistic
    number    Calls.
  metrics.[N].sealVerifyBusiStatistic
    number    Number of seal verifications.
  metrics.[N].pkiSignBusiStatistic
    number    Signature.
  metrics.[N].secauthBusiStatistic
    number    Password verification.
  metrics.[N].sealSignBusiStatistic
    number    Seals.
  metrics.[N].splitBusiStatistic
    number    Signatures.
  metrics.[N].svsRandomBusiStatistic
    number    SVS random generation.
  metrics.[N].svsEncryptBusiStatistic
    number    SVS encryption.
  metrics.[N].smsDecBusiStatistic
    number    Decryption.
  metrics.[N].svsDigestBusiStatistic
    number    SVS hash.
  metrics.[N].svsDecodeBusiStatistic
    number    SVS decoding.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "metric_name": "CCSP API calling.",
  "metrics": [
    {
      "kmsBusiStatistic": 0,
      "pkiDecryptBusiStatistic": 0,
      "pkiDigestBusiStatistic": 0,
      "pkiEncryptBusiStatistic": 0,
      "pkiGenerateKeyBusiStatistic": 0,
      "pkiRandomBusiStatistic": 0,
      "pkiSignBusiStatistic": 0,
      "pkiVerifyBusiStatistic": 0,
      "sealSignBusiStatistic": 0,
      "sealVerifyBusiStatistic": 0,
      "secauthBusiStatistic": 0,
      "smsDecBusiStatistic": 0,
      "splitBusiStatistic": 0,
      "svsCertBusiStatistic": 0,
      "svsDecodeBusiStatistic": 0,
      "svsDecryptBusiStatistic": 0,
      "svsDigestBusiStatistic": 0,
      "svsEncodeBusiStatistic": 0,
      "svsEncryptBusiStatistic": 0,
      "svsRandomBusiStatistic": 0,
      "svsSignBusiStatistic": 0,
      "svsVerifyBusiStatistic": 0,
      "timestamp": 1757146827459,
      "tsaApplyBusiStatistic": 0,
      "tsaParseBusiStatistic": 0,
      "tsaVerifyBusiStatistic": 0
    },
    {
      "kmsBusiStatistic": 0,
      "pkiDecryptBusiStatistic": 0,
      "pkiDigestBusiStatistic": 0,
      "pkiEncryptBusiStatistic": 0,
      "pkiGenerateKeyBusiStatistic": 0,
      "pkiRandomBusiStatistic": 0,
      "pkiSignBusiStatistic": 0,
      "pkiVerifyBusiStatistic": 0,
      "sealSignBusiStatistic": 0,
      "sealVerifyBusiStatistic": 0,
      "secauthBusiStatistic": 0,
      "smsDecBusiStatistic": 0,
      "splitBusiStatistic": 0,
      "svsCertBusiStatistic": 0,
      "svsDecodeBusiStatistic": 0,
      "svsDecryptBusiStatistic": 0,
      "svsDigestBusiStatistic": 0,
      "svsEncodeBusiStatistic": 0,
      "svsEncryptBusiStatistic": 0,
      "svsRandomBusiStatistic": 0,
      "svsSignBusiStatistic": 0,
      "svsVerifyBusiStatistic": 0,
      "timestamp": 1757406027459,
      "tsaApplyBusiStatistic": 0,
      "tsaParseBusiStatistic": 0,
      "tsaVerifyBusiStatistic": 0
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
