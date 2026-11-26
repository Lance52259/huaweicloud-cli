# createExtensionsV1beta1NamespacedIngress

This API is used to create an HTTP ingress. The associated backend service is Redis:8080. A load balancer from ELB is used as the ingress controller. The IP address of the load balancer is 192.168.137.182, and the port number is 6071.

>

To display the ingress on the **Access Settings** tab of the CCI workload details page, you need to add labels to the created ingress. The added labels must meet the following requirements:

- The labels set for the Service must be the same as the **matchLabels** settings under **selector** of the workload.

For example, **matchLabels** is set as follows:

  ```json
  "spec": {
          "replicas": 1,
          "selector": {
              "matchLabels": {
                  "app": "redis"
              }
          }
  ```

- **labels** must be set to **"app": "redis"** for the Service.

  ```json
  "metadata": {
      "name": "redis",
      "labels": {
          "app": "redis"
      }
  ```

**serviceName** defined in the ingress must be the same as the name of the Service.

- Service: CCI (CCI)
- API Version: v1
- Request: `POST /apis/extensions/v1beta1/namespaces/{{namespace}}/ingresses`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --namespace
    required    string    path    object name and auth scope, such as for teams and projects
  --dryRun
    optional    string    query    When present, indicates that modifications should not be persisted. An invalid or unrecognized dryRun directive will result in an error response and no further processing of the request. Valid values are: - All: all dry run stages will be processed
  --fieldManager
    optional    string    query    fieldManager is a name associated with the actor or entity thatis making these changes. The value must be less than or 128 characters long,and only contain printable characters, as defined by https://golang.org/pkg/unicode/#IsPrint.
  --pretty
    optional    string    query    If 'true', then the output is pretty printed.
  --apiVersion
    optional    string    body    APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources
  --kind
    optional    string    body    Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  --metadata.annotations.{*}
    optional    string    body    Annotations is an unstructured key value map stored with a resource that may be set by external tools to store and retrieve arbitrary metadata. They are not queryable and should be preserved when modifying objects. More info: http://kubernetes.io/docs/user-guide/annotations
  --metadata.clusterName
    optional    string    body    The name of the cluster which the object belongs to. This isused to distinguish resources with same name and namespace in differentclusters. This field is not set anywhere right now and apiserver is goingto ignore it if set in create or update request.
  --metadata.creationTimestamp
    optional    string    body    Time is a wrapper around time.Time which supports correct marshalingto YAML and JSON. Wrappers are provided for many of the factory methods thatthe time package offers.
  --metadata.deletionGracePeriodSeconds
    optional    integer    body    Number of seconds allowed for this object to gracefully terminatebefore it will be removed from the system. Only set when deletionTimestampis also set. May only be shortened. Read-only.
  --metadata.deletionTimestamp
    optional    string    body    Time is a wrapper around time.Time which supports correct marshalingto YAML and JSON. Wrappers are provided for many of the factory methods thatthe time package offers.
  --metadata.finalizers.[N]
    optional    array<string>    body    Must be empty before the object is deleted from the registry.Each entry is an identifier for the responsible component that will removethe entry from the list. If the deletionTimestamp of the object is non-nil,entries in this list can only be removed. Finalizers may be processed andremoved in any order. Order is NOT enforced because it introduces significantrisk of stuck finalizers. finalizers is a shared field, any actor with permissioncan reorder it. If the finalizer list is processed in order, then this canlead to a situation in which the component responsible for the first finalizerin the list is waiting for a signal (field value, external system, or other)produced by a component responsible for a finalizer later in the list, resultingin a deadlock. Without enforced ordering finalizers are free to order amongstthemselves and are not vulnerable to ordering changes in the list.
  --metadata.generateName
    optional    string    body    GenerateName is an optional prefix, used by the server, to generate a unique name ONLY IF the Name field has not been provided. If this field is used, the name returned to the client will be different than the name passed. This value will also be combined with a unique suffix. The provided value has the same validation rules as the Name field, and may be truncated by the length of the suffix required to make the value unique on the server.
    
    If this field is specified and the generated name exists, the server will NOT return a 409 - instead, it will either return 201 Created or 500 with Reason ServerTimeout indicating a unique name could not be found in the time allotted, and the client should retry (optionally after the time indicated in the Retry-After header).
    
    Applied only if Name is not specified. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#idempotency
  --metadata.generation
    optional    integer    body    A sequence number representing a specific generation of the desiredstate. Populated by the system. Read-only.
  --metadata.labels.{*}
    optional    string    body    Map of string keys and values that can be used to organize and categorize (scope and select) objects. May match selectors of replication controllers and services. More info: http://kubernetes.io/docs/user-guide/labels
  --metadata.managedFields.[N].apiVersion
    optional    string    body    APIVersion defines the version of this resource that this fieldset applies to. The format is "group/version" just like the top-level APIVersionfield. It is necessary to track the version of a field set because it cannotbe automatically converted.
  --metadata.managedFields.[N].fieldsType
    optional    string    body    FieldsType is the discriminator for the different fields format and version. There is currently only one possible value: "FieldsV1"
  --metadata.managedFields.[N].fieldsV1
    optional    object    body    FieldsV1 stores a set of fields in a data structure like a Trie, in JSON format.
    
    Each key is either a '.' representing the field itself, and will always map to an empty set, or a string representing a sub-field or item. The string will follow one of these four formats: 'f:<name>', where <name> is the name of a field in a struct, or key in a map 'v:<value>', where <value> is the exact json formatted value of a list item 'i:<index>', where <index> is position of a item in a list 'k:<keys>', where <keys> is a map of  a list item's key fields to their unique values If a key maps to an empty Fields value, the field that key represents is part of the set.
    
    The exact format is defined in sigs.k8s.io/structured-merge-diff
  --metadata.managedFields.[N].manager
    optional    string    body    Manager is an identifier of the workflow managing these fields.
  --metadata.managedFields.[N].operation
    optional    string    body    Operation is the type of operation which lead to this ManagedFieldsEntrybeing created. The only valid values for this field are 'Apply' and 'Update'.
  --metadata.managedFields.[N].time
    optional    string    body    Time is a wrapper around time.Time which supports correct marshalingto YAML and JSON. Wrappers are provided for many of the factory methods thatthe time package offers.
  --metadata.name
    optional    string    body    Name must be unique within a namespace. Is required when creating resources, although some resources may allow a client to request the generation of an appropriate name automatically. Name is primarily intended for creation idempotence and configuration definition. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/identifiers#names
  --metadata.namespace
    optional    string    body    Namespace defines the space within which each name must be unique. An empty namespace is equivalent to the "default" namespace, but "default" is the canonical representation. Not all objects are required to be scoped to a namespace - the value of this field for those objects will be empty.
    
    Must be a DNS_LABEL. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/namespaces
  --metadata.ownerReferences.[N].apiVersion
    optional    string    body    API version of the referent.
  --metadata.ownerReferences.[N].blockOwnerDeletion
    optional    boolean    body    If true, AND if the owner has the "foregroundDeletion" finalizer,then the owner cannot be deleted from the key-value store until this referenceis removed. Defaults to false. To set this field, a user needs "delete"permission of the owner, otherwise 422 (Unprocessable Entity) will be returned.
  --metadata.ownerReferences.[N].controller
    optional    boolean    body    If true, this reference points to the managing controller.
  --metadata.ownerReferences.[N].kind
    optional    string    body    Kind of the referent. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  --metadata.ownerReferences.[N].name
    optional    string    body    Name of the referent. More info: http://kubernetes.io/docs/user-guide/identifiers#names
  --metadata.ownerReferences.[N].uid
    optional    string    body    UID of the referent. More info: http://kubernetes.io/docs/user-guide/identifiers#uids
  --metadata.resourceVersion
    optional    string    body    An opaque value that represents the internal version of this object that can be used by clients to determine when objects have changed. May be used for optimistic concurrency, change detection, and the watch operation on a resource or set of resources. Clients must treat these values as opaque and passed unmodified back to the server. They may only be valid for a particular resource or set of resources.
    
    Populated by the system. Read-only. Value must be treated as opaque by clients and . More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#concurrency-control-and-consistency
  --metadata.selfLink
    optional    string    body    SelfLink is a URL representing this object. Populated by the system. Read-only.
    
    DEPRECATED Kubernetes will stop propagating this field in 1.20 release and the field is planned to be removed in 1.21 release.
  --metadata.uid
    optional    string    body    UID is the unique in time and space value for this object. It is typically generated by the server on successful creation of a resource and is not allowed to change on PUT operations.
    
    Populated by the system. Read-only. More info: http://kubernetes.io/docs/user-guide/identifiers#uids
  --spec.backend.resource.apiGroup
    optional    string    body    APIGroup is the group for the resource being referenced. If APIGroupis not specified, the specified Kind must be in the core API group. Forany other third-party types, APIGroup is required.
  --spec.backend.resource.kind
    optional    string    body    Kind is the type of resource being referenced
  --spec.backend.resource.name
    optional    string    body    Name is the name of resource being referenced
  --spec.backend.serviceName
    optional    string    body    Specifies the name of the referenced service.
  --spec.backend.servicePort
    optional    string    body    IntOrString is a type that can hold an int32 or a string. When usedin JSON or YAML marshalling and unmarshalling, it produces or consumes the innertype. This allows you to have, for example, a JSON field that can accept aname or number.
  --spec.ingressClassName
    optional    string    body    IngressClassName is the name of the IngressClass cluster resource.The associated IngressClass defines which controller will implement theresource. This replaces the deprecated `kubernetes.io/ingress.class` annotation.For backwards compatibility, when that annotation is set, it must be givenprecedence over this field. The controller may emit a warning if the fieldand annotation have different values. Implementations of this API shouldignore Ingresses without a class specified. An IngressClass resource maybe marked as default, which can be used to set a default value for thisfield. For more information, refer to the IngressClass documentation.
  --spec.rules.[N].host
    optional    string    body    Host is the fully qualified domain name of a network host, as defined by RFC 3986. Note the following deviations from the "host" part of the URI as defined in RFC 3986: 1. IPs are not allowed. Currently an IngressRuleValue can only apply to
       the IP in the Spec of the parent Ingress.
    2. The `:` delimiter is not respected because ports are not allowed.
    	  Currently the port of an Ingress is implicitly :80 for http and
    	  :443 for https.
    Both these may change in the future. Incoming requests are matched against the host before the IngressRuleValue. If the host is unspecified, the Ingress routes all traffic based on the specified IngressRuleValue.
    
    Host can be "precise" which is a domain name without the terminating dot of a network host (e.g. "foo.bar.com") or "wildcard", which is a domain name prefixed with a single wildcard label (e.g. "*.foo.com"). The wildcard character '*' must appear by itself as the first DNS label and matches only a single label. You cannot have a wildcard label by itself (e.g. Host == "*"). Requests will be matched against the Host field in the following way: 1. If Host is precise, the request matches this rule if the http host header is equal to Host. 2. If Host is a wildcard, then the request matches this rule if the http host header is to equal to the suffix (removing the first label) of the wildcard rule.
  --spec.rules.[N].http.paths.[N].backend.resource.apiGroup
    optional    string    body    APIGroup is the group for the resource being referenced. If APIGroupis not specified, the specified Kind must be in the core API group. Forany other third-party types, APIGroup is required.
  --spec.rules.[N].http.paths.[N].backend.resource.kind
    optional    string    body    Kind is the type of resource being referenced
  --spec.rules.[N].http.paths.[N].backend.resource.name
    optional    string    body    Name is the name of resource being referenced
  --spec.rules.[N].http.paths.[N].backend.serviceName
    optional    string    body    Specifies the name of the referenced service.
  --spec.rules.[N].http.paths.[N].backend.servicePort
    optional    string    body    IntOrString is a type that can hold an int32 or a string. When usedin JSON or YAML marshalling and unmarshalling, it produces or consumes the innertype. This allows you to have, for example, a JSON field that can accept aname or number.
  --spec.rules.[N].http.paths.[N].path
    optional    string    body    Path is matched against the path of an incoming request. Currentlyit can contain characters disallowed from the conventional "path" part ofa URL as defined by RFC 3986. Paths must begin with a '/'. When unspecified,all paths from incoming requests are matched.
  --spec.rules.[N].http.paths.[N].pathType
    optional    string    body    PathType determines the interpretation of the Path matching. PathType can be one of the following values: * Exact: Matches the URL path exactly. * Prefix: Matches based on a URL path prefix split by '/'. Matching is
      done on a path element by element basis. A path element refers is the
      list of labels in the path split by the '/' separator. A request is a
      match for path p if every p is an element-wise prefix of p of the
      request path. Note that if the last element of the path is a substring
      of the last element in request path, it is not a match (e.g. /foo/bar
      matches /foo/bar/baz, but does not match /foo/barbaz).
    * ImplementationSpecific: Interpretation of the Path matching is up to
      the IngressClass. Implementations can treat this as a separate PathType
      or treat it identically to Prefix or Exact path types.
    Implementations are required to support all path types. Defaults to ImplementationSpecific.
  --spec.rules.[N].http.paths.[N].property.{*}
    optional    string    body    Extension property on the path.
  --spec.tls.[N].hosts.[N]
    optional    array<string>    body    Hosts are a list of hosts included in the TLS certificate. Thevalues in this list must match the name/s used in the tlsSecret. Defaultsto the wildcard host setting for the loadbalancer controller fulfillingthis Ingress, if left unspecified.
  --spec.tls.[N].secretName
    optional    string    body    SecretName is the name of the secret used to terminate SSL trafficon 443. Field is left optional to allow SSL routing based on SNI hostnamealone. If the SNI host in a listener conflicts with the "Host" header fieldused by an IngressRule, the SNI host is used for termination and value ofthe Host header is used for routing.
  --status.loadBalancer.ingress.[N].hostname
    optional    string    body    Hostname is set for load-balancer ingress points that are DNSbased (typically AWS load-balancers)
  --status.loadBalancer.ingress.[N].ip
    optional    string    body    IP is set for load-balancer ingress points that are IP based(typically GCE or OpenStack load-balancers)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCI createExtensionsV1beta1NamespacedIngress/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCI createExtensionsV1beta1NamespacedIngress/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "apiVersion": "string",
    "kind": "string",
    "metadata": {
      "annotations": {
        "{*}": "value"
      },
      "clusterName": "string",
      "creationTimestamp": "string",
      "deletionGracePeriodSeconds": 0,
      "deletionTimestamp": "string",
      "finalizers": [
        {}
      ],
      "generateName": "string",
      "generation": 0,
      "labels": {
        "{*}": "value"
      },
      "managedFields": [
        {
          "apiVersion": "string",
          "fieldsType": "string",
          "fieldsV1": {},
          "manager": "string",
          "operation": "string",
          "time": "string"
        }
      ],
      "name": "string",
      "namespace": "string",
      "ownerReferences": [
        {
          "apiVersion": "string",
          "blockOwnerDeletion": true,
          "controller": true,
          "kind": "string",
          "name": "string",
          "uid": "string"
        }
      ],
      "resourceVersion": "string",
      "selfLink": "string",
      "uid": "string"
    },
    "spec": {
      "backend": {
        "resource": {
          "apiGroup": "string",
          "kind": "string",
          "name": "string"
        },
        "serviceName": "string",
        "servicePort": "string"
      },
      "ingressClassName": "string",
      "rules": [
        {
          "host": "string",
          "http": {
            "paths": [
              {
                "backend": {
                  "resource": {
                    "apiGroup": "string",
                    "kind": "string",
                    "name": "string"
                  },
                  "serviceName": "string",
                  "servicePort": "string"
                },
                "path": "string",
                "pathType": "string",
                "property": {
                  "{*}": "value"
                }
              }
            ]
          }
        }
      ],
      "tls": [
        {
          "hosts": [
            {}
          ],
          "secretName": "string"
        }
      ]
    },
    "status": {
      "loadBalancer": {
        "ingress": [
          {
            "hostname": "string",
            "ip": "string"
          }
        ]
      }
    }
  },
  "path": {
    "namespace": "value"
  },
  "query": {
    "dryRun": "value",
    "fieldManager": "value",
    "pretty": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CCI createExtensionsV1beta1NamespacedIngress/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  apiVersion
    string    APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources
  kind
    string    Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  metadata.annotations.{*}
    string    Annotations is an unstructured key value map stored with a resource that may be set by external tools to store and retrieve arbitrary metadata. They are not queryable and should be preserved when modifying objects. More info: http://kubernetes.io/docs/user-guide/annotations
  metadata.clusterName
    string    The name of the cluster which the object belongs to. This isused to distinguish resources with same name and namespace in differentclusters. This field is not set anywhere right now and apiserver is goingto ignore it if set in create or update request.
  metadata.creationTimestamp
    string    Time is a wrapper around time.Time which supports correct marshalingto YAML and JSON. Wrappers are provided for many of the factory methods thatthe time package offers.
  metadata.deletionGracePeriodSeconds
    integer    Number of seconds allowed for this object to gracefully terminatebefore it will be removed from the system. Only set when deletionTimestampis also set. May only be shortened. Read-only.
  metadata.deletionTimestamp
    string    Time is a wrapper around time.Time which supports correct marshalingto YAML and JSON. Wrappers are provided for many of the factory methods thatthe time package offers.
  metadata.finalizers.[N]
    array<string>    Must be empty before the object is deleted from the registry.Each entry is an identifier for the responsible component that will removethe entry from the list. If the deletionTimestamp of the object is non-nil,entries in this list can only be removed. Finalizers may be processed andremoved in any order. Order is NOT enforced because it introduces significantrisk of stuck finalizers. finalizers is a shared field, any actor with permissioncan reorder it. If the finalizer list is processed in order, then this canlead to a situation in which the component responsible for the first finalizerin the list is waiting for a signal (field value, external system, or other)produced by a component responsible for a finalizer later in the list, resultingin a deadlock. Without enforced ordering finalizers are free to order amongstthemselves and are not vulnerable to ordering changes in the list.
  metadata.generateName
    string    GenerateName is an optional prefix, used by the server, to generate a unique name ONLY IF the Name field has not been provided. If this field is used, the name returned to the client will be different than the name passed. This value will also be combined with a unique suffix. The provided value has the same validation rules as the Name field, and may be truncated by the length of the suffix required to make the value unique on the server.
    
    If this field is specified and the generated name exists, the server will NOT return a 409 - instead, it will either return 201 Created or 500 with Reason ServerTimeout indicating a unique name could not be found in the time allotted, and the client should retry (optionally after the time indicated in the Retry-After header).
    
    Applied only if Name is not specified. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#idempotency
  metadata.generation
    integer    A sequence number representing a specific generation of the desiredstate. Populated by the system. Read-only.
  metadata.labels.{*}
    string    Map of string keys and values that can be used to organize and categorize (scope and select) objects. May match selectors of replication controllers and services. More info: http://kubernetes.io/docs/user-guide/labels
  metadata.managedFields.[N].apiVersion
    string    APIVersion defines the version of this resource that this fieldset applies to. The format is "group/version" just like the top-level APIVersionfield. It is necessary to track the version of a field set because it cannotbe automatically converted.
  metadata.managedFields.[N].fieldsType
    string    FieldsType is the discriminator for the different fields format and version. There is currently only one possible value: "FieldsV1"
  metadata.managedFields.[N].fieldsV1
    object    FieldsV1 stores a set of fields in a data structure like a Trie, in JSON format.
    
    Each key is either a '.' representing the field itself, and will always map to an empty set, or a string representing a sub-field or item. The string will follow one of these four formats: 'f:<name>', where <name> is the name of a field in a struct, or key in a map 'v:<value>', where <value> is the exact json formatted value of a list item 'i:<index>', where <index> is position of a item in a list 'k:<keys>', where <keys> is a map of  a list item's key fields to their unique values If a key maps to an empty Fields value, the field that key represents is part of the set.
    
    The exact format is defined in sigs.k8s.io/structured-merge-diff
  metadata.managedFields.[N].manager
    string    Manager is an identifier of the workflow managing these fields.
  metadata.managedFields.[N].operation
    string    Operation is the type of operation which lead to this ManagedFieldsEntrybeing created. The only valid values for this field are 'Apply' and 'Update'.
  metadata.managedFields.[N].time
    string    Time is a wrapper around time.Time which supports correct marshalingto YAML and JSON. Wrappers are provided for many of the factory methods thatthe time package offers.
  metadata.name
    string    Name must be unique within a namespace. Is required when creating resources, although some resources may allow a client to request the generation of an appropriate name automatically. Name is primarily intended for creation idempotence and configuration definition. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/identifiers#names
  metadata.namespace
    string    Namespace defines the space within which each name must be unique. An empty namespace is equivalent to the "default" namespace, but "default" is the canonical representation. Not all objects are required to be scoped to a namespace - the value of this field for those objects will be empty.
    
    Must be a DNS_LABEL. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/namespaces
  metadata.ownerReferences.[N].apiVersion
    string    API version of the referent.
  metadata.ownerReferences.[N].blockOwnerDeletion
    boolean    If true, AND if the owner has the "foregroundDeletion" finalizer,then the owner cannot be deleted from the key-value store until this referenceis removed. Defaults to false. To set this field, a user needs "delete"permission of the owner, otherwise 422 (Unprocessable Entity) will be returned.
  metadata.ownerReferences.[N].controller
    boolean    If true, this reference points to the managing controller.
  metadata.ownerReferences.[N].kind
    string    Kind of the referent. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  metadata.ownerReferences.[N].name
    string    Name of the referent. More info: http://kubernetes.io/docs/user-guide/identifiers#names
  metadata.ownerReferences.[N].uid
    string    UID of the referent. More info: http://kubernetes.io/docs/user-guide/identifiers#uids
  metadata.resourceVersion
    string    An opaque value that represents the internal version of this object that can be used by clients to determine when objects have changed. May be used for optimistic concurrency, change detection, and the watch operation on a resource or set of resources. Clients must treat these values as opaque and passed unmodified back to the server. They may only be valid for a particular resource or set of resources.
    
    Populated by the system. Read-only. Value must be treated as opaque by clients and . More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#concurrency-control-and-consistency
  metadata.selfLink
    string    SelfLink is a URL representing this object. Populated by the system. Read-only.
    
    DEPRECATED Kubernetes will stop propagating this field in 1.20 release and the field is planned to be removed in 1.21 release.
  metadata.uid
    string    UID is the unique in time and space value for this object. It is typically generated by the server on successful creation of a resource and is not allowed to change on PUT operations.
    
    Populated by the system. Read-only. More info: http://kubernetes.io/docs/user-guide/identifiers#uids
  spec.backend.resource.apiGroup
    string    APIGroup is the group for the resource being referenced. If APIGroupis not specified, the specified Kind must be in the core API group. Forany other third-party types, APIGroup is required.
  spec.backend.resource.kind
    string    Kind is the type of resource being referenced
  spec.backend.resource.name
    string    Name is the name of resource being referenced
  spec.backend.serviceName
    string    Specifies the name of the referenced service.
  spec.backend.servicePort
    string    IntOrString is a type that can hold an int32 or a string. When usedin JSON or YAML marshalling and unmarshalling, it produces or consumes the innertype. This allows you to have, for example, a JSON field that can accept aname or number.
  spec.ingressClassName
    string    IngressClassName is the name of the IngressClass cluster resource.The associated IngressClass defines which controller will implement theresource. This replaces the deprecated `kubernetes.io/ingress.class` annotation.For backwards compatibility, when that annotation is set, it must be givenprecedence over this field. The controller may emit a warning if the fieldand annotation have different values. Implementations of this API shouldignore Ingresses without a class specified. An IngressClass resource maybe marked as default, which can be used to set a default value for thisfield. For more information, refer to the IngressClass documentation.
  spec.rules.[N].host
    string    Host is the fully qualified domain name of a network host, as defined by RFC 3986. Note the following deviations from the "host" part of the URI as defined in RFC 3986: 1. IPs are not allowed. Currently an IngressRuleValue can only apply to
       the IP in the Spec of the parent Ingress.
    2. The `:` delimiter is not respected because ports are not allowed.
    	  Currently the port of an Ingress is implicitly :80 for http and
    	  :443 for https.
    Both these may change in the future. Incoming requests are matched against the host before the IngressRuleValue. If the host is unspecified, the Ingress routes all traffic based on the specified IngressRuleValue.
    
    Host can be "precise" which is a domain name without the terminating dot of a network host (e.g. "foo.bar.com") or "wildcard", which is a domain name prefixed with a single wildcard label (e.g. "*.foo.com"). The wildcard character '*' must appear by itself as the first DNS label and matches only a single label. You cannot have a wildcard label by itself (e.g. Host == "*"). Requests will be matched against the Host field in the following way: 1. If Host is precise, the request matches this rule if the http host header is equal to Host. 2. If Host is a wildcard, then the request matches this rule if the http host header is to equal to the suffix (removing the first label) of the wildcard rule.
  spec.rules.[N].http.paths.[N].backend.resource.apiGroup
    string    APIGroup is the group for the resource being referenced. If APIGroupis not specified, the specified Kind must be in the core API group. Forany other third-party types, APIGroup is required.
  spec.rules.[N].http.paths.[N].backend.resource.kind
    string    Kind is the type of resource being referenced
  spec.rules.[N].http.paths.[N].backend.resource.name
    string    Name is the name of resource being referenced
  spec.rules.[N].http.paths.[N].backend.serviceName
    string    Specifies the name of the referenced service.
  spec.rules.[N].http.paths.[N].backend.servicePort
    string    IntOrString is a type that can hold an int32 or a string. When usedin JSON or YAML marshalling and unmarshalling, it produces or consumes the innertype. This allows you to have, for example, a JSON field that can accept aname or number.
  spec.rules.[N].http.paths.[N].path
    string    Path is matched against the path of an incoming request. Currentlyit can contain characters disallowed from the conventional "path" part ofa URL as defined by RFC 3986. Paths must begin with a '/'. When unspecified,all paths from incoming requests are matched.
  spec.rules.[N].http.paths.[N].pathType
    string    PathType determines the interpretation of the Path matching. PathType can be one of the following values: * Exact: Matches the URL path exactly. * Prefix: Matches based on a URL path prefix split by '/'. Matching is
      done on a path element by element basis. A path element refers is the
      list of labels in the path split by the '/' separator. A request is a
      match for path p if every p is an element-wise prefix of p of the
      request path. Note that if the last element of the path is a substring
      of the last element in request path, it is not a match (e.g. /foo/bar
      matches /foo/bar/baz, but does not match /foo/barbaz).
    * ImplementationSpecific: Interpretation of the Path matching is up to
      the IngressClass. Implementations can treat this as a separate PathType
      or treat it identically to Prefix or Exact path types.
    Implementations are required to support all path types. Defaults to ImplementationSpecific.
  spec.rules.[N].http.paths.[N].property.{*}
    string    Extension property on the path.
  spec.tls.[N].hosts.[N]
    array<string>    Hosts are a list of hosts included in the TLS certificate. Thevalues in this list must match the name/s used in the tlsSecret. Defaultsto the wildcard host setting for the loadbalancer controller fulfillingthis Ingress, if left unspecified.
  spec.tls.[N].secretName
    string    SecretName is the name of the secret used to terminate SSL trafficon 443. Field is left optional to allow SSL routing based on SNI hostnamealone. If the SNI host in a listener conflicts with the "Host" header fieldused by an IngressRule, the SNI host is used for termination and value ofthe Host header is used for routing.
  status.loadBalancer.ingress.[N].hostname
    string    Hostname is set for load-balancer ingress points that are DNSbased (typically AWS load-balancers)
  status.loadBalancer.ingress.[N].ip
    string    IP is set for load-balancer ingress points that are IP based(typically GCE or OpenStack load-balancers)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "extensions/v1beta1",
  "kind": "Ingress",
  "metadata": {
    "annotations": {
      "kubernetes.io/elb.id": "2d48d034-6046-48db-8bb2-53c67e8148b5",
      "kubernetes.io/elb.port": "6071"
    },
    "creationTimestamp": "2018-09-04T02:16:14Z",
    "generation": 1,
    "labels": {
      "app": "redis",
      "isExternal": "true",
      "zone": "data"
    },
    "name": "redis",
    "namespace": "namespace-test",
    "resourceVersion": "5161127",
    "selfLink": "/apis/extensions/v1beta1/namespaces/namespace-test/ingresses/redis",
    "uid": "7f86c310-afe8-11e8-b6ef-f898ef6c78b4"
  },
  "spec": {
    "rules": [
      {
        "http": {
          "paths": [
            {
              "backend": {
                "serviceName": "redis",
                "servicePort": 8080
              },
              "path": "/"
            }
          ]
        }
      }
    ]
  },
  "status": {
    "loadBalancer": {}
  }
}
```
### Successful response example (HTTP 201)

```json
{
  "apiVersion": "string",
  "kind": "string",
  "metadata": {
    "annotations": {
      "{*}": "string"
    },
    "clusterName": "string",
    "creationTimestamp": "string",
    "deletionGracePeriodSeconds": 0,
    "deletionTimestamp": "string",
    "finalizers": [
      "string"
    ],
    "generateName": "string",
    "generation": 0,
    "labels": {
      "{*}": "string"
    },
    "managedFields": [
      {
        "apiVersion": "string",
        "fieldsType": "string",
        "fieldsV1": {},
        "manager": "string",
        "operation": "string",
        "time": "string"
      }
    ],
    "name": "string",
    "namespace": "string",
    "ownerReferences": [
      {
        "apiVersion": "string",
        "blockOwnerDeletion": true,
        "controller": true,
        "kind": "string",
        "name": "string",
        "uid": "string"
      }
    ],
    "resourceVersion": "string",
    "selfLink": "string",
    "uid": "string"
  },
  "spec": {
    "backend": {
      "resource": {
        "apiGroup": "string",
        "kind": "string",
        "name": "string"
      },
      "serviceName": "string",
      "servicePort": "string"
    },
    "ingressClassName": "string",
    "rules": [
      {
        "host": "string",
        "http": {
          "paths": [
            {
              "backend": {
                "resource": {
                  "apiGroup": "string",
                  "kind": "string",
                  "name": "string"
                },
                "serviceName": "string",
                "servicePort": "string"
              },
              "path": "string",
              "pathType": "string",
              "property": {
                "{*}": "string"
              }
            }
          ]
        }
      }
    ],
    "tls": [
      {
        "hosts": [
          "string"
        ],
        "secretName": "string"
      }
    ]
  },
  "status": {
    "loadBalancer": {
      "ingress": [
        {
          "hostname": "string",
          "ip": "string"
        }
      ]
    }
  }
}
```
### Successful response example (HTTP 202)

```json
{
  "apiVersion": "string",
  "kind": "string",
  "metadata": {
    "annotations": {
      "{*}": "string"
    },
    "clusterName": "string",
    "creationTimestamp": "string",
    "deletionGracePeriodSeconds": 0,
    "deletionTimestamp": "string",
    "finalizers": [
      "string"
    ],
    "generateName": "string",
    "generation": 0,
    "labels": {
      "{*}": "string"
    },
    "managedFields": [
      {
        "apiVersion": "string",
        "fieldsType": "string",
        "fieldsV1": {},
        "manager": "string",
        "operation": "string",
        "time": "string"
      }
    ],
    "name": "string",
    "namespace": "string",
    "ownerReferences": [
      {
        "apiVersion": "string",
        "blockOwnerDeletion": true,
        "controller": true,
        "kind": "string",
        "name": "string",
        "uid": "string"
      }
    ],
    "resourceVersion": "string",
    "selfLink": "string",
    "uid": "string"
  },
  "spec": {
    "backend": {
      "resource": {
        "apiGroup": "string",
        "kind": "string",
        "name": "string"
      },
      "serviceName": "string",
      "servicePort": "string"
    },
    "ingressClassName": "string",
    "rules": [
      {
        "host": "string",
        "http": {
          "paths": [
            {
              "backend": {
                "resource": {
                  "apiGroup": "string",
                  "kind": "string",
                  "name": "string"
                },
                "serviceName": "string",
                "servicePort": "string"
              },
              "path": "string",
              "pathType": "string",
              "property": {
                "{*}": "string"
              }
            }
          ]
        }
      }
    ],
    "tls": [
      {
        "hosts": [
          "string"
        ],
        "secretName": "string"
      }
    ]
  },
  "status": {
    "loadBalancer": {
      "ingress": [
        {
          "hostname": "string",
          "ip": "string"
        }
      ]
    }
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
