# AssumeAgencyForPodIdentity

The API is used to assume for temporary credentials of pod-identity association

- Service: CCE (CCE)
- API Version: v3
- Request: `POST /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/assume-agency-for-pod-identity`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml).
  --token
    required    string    body    **Definition**: 
    Token of the service account related to the pod-identity association
    **Constraints**: 
    N/A 
    **Range**: 
    N/A 
    **Default Value**: 
    N/A
```

## Examples

```bash
hcloud CCE AssumeAgencyForPodIdentity/v3 --cli-profile=profileName --project_id=value --cluster_id=value --token=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  assumedAgency.urn
    string    **Definition**: 
    Identity of the agency, which is in format of: sts::{account_id}::assumed-agency:{agency_name}/{agency_session_name}
    **Constraints**: 
    N/A 
    **Range**: 
    N/A 
    **Default Value**: 
    N/A
  assumedAgency.id
    string    **Definition**: 
    ID attribute of the agency, which is in format of: {agency_id}:{agency_session_name}
    **Constraints**: 
    N/A 
    **Range**: 
    N/A 
    **Default Value**: 
    N/A
  audience
    string    **Definition**: 
    The audience attribute passed in when issuing credentials. It is fixed to 'service.cce.pods'. The field will only return when the pod-identity association is of trust agency
    **Constraints**: 
    N/A 
    **Range**: 
    N/A 
    **Default Value**: 
    N/A
  credentials.accessKeyId
    string    **Definition**: 
    AK of temporary credentials
    **Constraints**: 
    N/A 
    **Range**: 
    N/A 
    **Default Value**: 
    N/A
  credentials.secretAccessKey
    string    **Definition**: 
    SK of temporary credentials
    **Constraints**: 
    N/A 
    **Range**: 
    N/A 
    **Default Value**: 
    N/A
  credentials.securityToken
    string    **Definition**: 
    Security_token of temporary credentials
    **Constraints**: 
    N/A 
    **Range**: 
    N/A 
    **Default Value**: 
    N/A
  credentials.expiration
    string    **Definition**: 
    The expiration time of temporary credentials
    **Constraints**: 
    N/A 
    **Range**: 
    N/A 
    **Default Value**: 
    N/A
  podIdentityAssociationId
    string    **Definition**: 
    Pod-identity association ID of the credentials
    **Constraints**: 
    N/A 
    **Range**: 
    N/A 
    **Default Value**: 
    N/A
  subject.namespace
    string    **Definition**: 
    Namespace of the service account
    **Constraints**: 
    N/A 
    **Range**: 
    N/A 
    **Default Value**: 
    N/A
  subject.serviceAccount
    string    **Definition**: 
    Name of the service account
    **Constraints**: 
    N/A 
    **Range**: 
    N/A 
    **Default Value**: 
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "assumedAgency": {
    "id": "011e7f329d2241e981a3d63bexxxxxx5:cce-{cluster_id}-{pod_id}-{random_UUID}",
    "urn": "sts::27680d67da6b47eb82d00a1a1xxxxxx5::assumed-agency:example-agency/cce-{cluster_id}-{pod_id}-{random_UUID}"
  },
  "audience": "service.cce.pods",
  "credentials": {
    "accessKeyId": "HSTANO...XBS55JLJ3",
    "expiration": "2022-09-07T03:27:51.158Z",
    "secretAccessKey": "EoWCQrr...SCcw4Whkt2aXKWAr",
    "securityToken": "hQpjbi1XXXXXX...XXXXXKbhBbA0TQ=="
  },
  "podIdentityAssociationId": "402358e8-2e3a-4531-bae7-fe9cbxxxxxx1",
  "subject": {
    "namespace": "example-namespace",
    "serviceAccount": "example-serviceaccount"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
