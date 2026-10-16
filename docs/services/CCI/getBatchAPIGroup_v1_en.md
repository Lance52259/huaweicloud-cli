# getBatchAPIGroup

This API is used to query an APIGroup (/apis/batch).

- Service: CCI (CCI)
- API Version: v1
- Request: `GET /apis/batch`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud CCI getBatchAPIGroup/v1 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  apiVersion
    string    APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources
  kind
    string    Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  name
    string    name is the name of the group.
  preferredVersion.groupVersion
    string    groupVersion specifies the API group and version in the form"group/version"
  preferredVersion.version
    string    version specifies the version in the form of "version". Thisis to save the clients the trouble of splitting the GroupVersion.
  serverAddressByClientCIDRs.[N].clientCIDR
    string    The CIDR with which clients can match their IP to figure outthe server address that they should use.
  serverAddressByClientCIDRs.[N].serverAddress
    string    Address of this server, suitable for a client that matches theabove CIDR. This can be a hostname, hostname:port, IP or IP:port.
  versions.[N].groupVersion
    string    groupVersion specifies the API group and version in the form"group/version"
  versions.[N].version
    string    version specifies the version in the form of "version". Thisis to save the clients the trouble of splitting the GroupVersion.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "v1",
  "kind": "APIGroup",
  "name": "batch",
  "preferredVersion": {
    "groupVersion": "batch/v1",
    "version": "v1"
  },
  "versions": [
    {
      "groupVersion": "batch/v1",
      "version": "v1"
    },
    {
      "groupVersion": "batch/v1beta1",
      "version": "v1beta1"
    },
    {
      "groupVersion": "batch/v2alpha1",
      "version": "v2alpha1"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
