# createCoreV1NamespacedService

This API is used to create a Service.

- Service: CCI (CCI)
- API Version: v1
- Request: `POST /api/v1/namespaces/{{namespace}}/services`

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
  --spec.clusterIP
    optional    string    body    clusterIP is the IP address of the service and is usually assigned randomly by the master. If an address is specified manually and is not in use by others, it will be allocated to the service; otherwise, creation of the service will fail. This field can not be changed through updates. Valid values are "None", empty string (""), or a valid IP address. "None" can be specified for headless services when proxying is not required. Only applies to types ClusterIP, NodePort, and LoadBalancer. Ignored if type is ExternalName. More info: https://kubernetes.io/docs/concepts/services-networking/service/#virtual-ips-and-service-proxies
  --spec.externalIPs.[N]
    optional    array<string>    body    externalIPs is a list of IP addresses for which nodes in thecluster will also accept traffic for this service. These IPs are not managedby Kubernetes. The user is responsible for ensuring that traffic arrivesat a node with this IP. A common example is external load-balancers thatare not part of the Kubernetes system.
  --spec.externalName
    optional    string    body    externalName is the external reference that kubedns or equivalentwill return as a CNAME record for this service. No proxying will be involved.Must be a valid RFC-1123 hostname (https://tools.ietf.org/html/rfc1123)and requires Type to be ExternalName.
  --spec.externalTrafficPolicy
    optional    string    body    externalTrafficPolicy denotes if this Service desires to routeexternal traffic to node-local or cluster-wide endpoints. "Local" preservesthe client source IP and avoids a second hop for LoadBalancer and Nodeporttype services, but risks potentially imbalanced traffic spreading. "Cluster"obscures the client source IP and may cause a second hop to another node,but should have good overall load-spreading.
  --spec.healthCheckNodePort
    optional    integer    body    healthCheckNodePort specifies the healthcheck nodePort for theservice. If not specified, HealthCheckNodePort is created by the serviceapi backend with the allocated nodePort. Will use user-specified nodePortvalue if specified by the client. Only effects when Type is set to LoadBalancerand ExternalTrafficPolicy is set to Local.
  --spec.ipFamily
    optional    string    body    ipFamily specifies whether this Service has a preference fora particular IP family (e.g. IPv4 vs. IPv6) when the IPv6DualStack featuregate is enabled. In a dual-stack cluster, you can specify ipFamily whencreating a ClusterIP Service to determine whether the controller will allocatean IPv4 or IPv6 IP for it, and you can specify ipFamily when creating aheadless Service to determine whether it will have IPv4 or IPv6 Endpoints.In either case, if you do not specify an ipFamily explicitly, it will defaultto the cluster's primary IP family. This field is part of an alpha feature,and you should not make any assumptions about its semantics other than thosedescribed above. In particular, you should not assume that it can (or cannot)be changed after creation time; that it can only have the values "IPv4"and "IPv6"; or that its current value on a given Service correctly reflectsthe current state of that Service. (For ClusterIP Services, look at clusterIPto see if the Service is IPv4 or IPv6. For headless Services, look at theendpoints, which may be dual-stack in the future. For ExternalName Services,ipFamily has no meaning, but it may be set to an irrelevant value anyway.)
  --spec.loadBalancerIP
    optional    string    body    Only applies to Service Type: LoadBalancer LoadBalancer will get created with the IP specified in this field. This feature depends on whether the underlying cloud-provider supports specifying the loadBalancerIP when a load balancer is created. This field will be ignored if the cloud-provider does not support the feature.
  --spec.loadBalancerSourceRanges.[N]
    optional    array<string>    body    If specified and supported by the platform, this will restrict traffic through the cloud-provider load-balancer will be restricted to the specified client IPs. This field will be ignored if the cloud-provider does not support the feature." More info: https://kubernetes.io/docs/tasks/access-application-cluster/configure-cloud-provider-firewall/
  --spec.ports.[N].appProtocol
    optional    string    body    The application protocol for this port. This field follows standardKubernetes label syntax. Un-prefixed names are reserved for IANA standardservice names (as per RFC-6335 and http://www.iana.org/assignments/service-names).Non-standard protocols should use prefixed names such as mycompany.com/my-custom-protocol.This is a beta field that is guarded by the ServiceAppProtocol feature gateand enabled by default.
  --spec.ports.[N].name
    optional    string    body    The name of this port within the service. This must be a DNS_LABEL.All ports within a ServiceSpec must have unique names. When consideringthe endpoints for a Service, this must match the 'name' field in the EndpointPort.Optional if only one ServicePort is defined on this service.
  --spec.ports.[N].nodePort
    optional    integer    body    The port on each node on which this service is exposed when type=NodePort or LoadBalancer. Usually assigned by the system. If specified, it will be allocated to the service if unused or else creation of the service will fail. Default is to auto-allocate a port if the ServiceType of this Service requires one. More info: https://kubernetes.io/docs/concepts/services-networking/service/#type-nodeport
  --spec.ports.[N].port
    optional    integer    body    The port that will be exposed by this service.
  --spec.ports.[N].protocol
    optional    string    body    The IP protocol for this port. Supports "TCP", "UDP", and "SCTP".Default is TCP.
  --spec.ports.[N].targetPort
    optional    string    body    IntOrString is a type that can hold an int32 or a string. When usedin JSON or YAML marshalling and unmarshalling, it produces or consumes the innertype. This allows you to have, for example, a JSON field that can accept aname or number.
  --spec.publishNotReadyAddresses
    optional    boolean    body    publishNotReadyAddresses indicates that any agent which dealswith endpoints for this Service should disregard any indications of ready/not-ready.The primary use case for setting this field is for a StatefulSet's HeadlessService to propagate SRV DNS records for its Pods for the purpose of peerdiscovery. The Kubernetes controllers that generate Endpoints and EndpointSliceresources for Services interpret this to mean that all endpoints are considered"ready" even if the Pods themselves are not. Agents which consume only Kubernetesgenerated endpoints through the Endpoints or EndpointSlice resources cansafely assume this behavior.
  --spec.selector.{*}
    optional    string    body    Route service traffic to pods with label keys and values matching this selector. If empty or not present, the service is assumed to have an external process managing its endpoints, which Kubernetes will not modify. Only applies to types ClusterIP, NodePort, and LoadBalancer. Ignored if type is ExternalName. More info: https://kubernetes.io/docs/concepts/services-networking/service/
  --spec.sessionAffinity
    optional    string    body    Supports "ClientIP" and "None". Used to maintain session affinity. Enable client IP based session affinity. Must be ClientIP or None. Defaults to None. More info: https://kubernetes.io/docs/concepts/services-networking/service/#virtual-ips-and-service-proxies
  --spec.sessionAffinityConfig.clientIP.timeoutSeconds
    optional    integer    body    timeoutSeconds specifies the seconds of ClientIP type sessionsticky time. The value must be >0 && <=86400(for 1 day) if ServiceAffinity== "ClientIP". Default value is 10800(for 3 hours).
  --spec.topologyKeys.[N]
    optional    array<string>    body    topologyKeys is a preference-order list of topology keys whichimplementations of services should use to preferentially sort endpointswhen accessing this Service, it can not be used at the same time as externalTrafficPolicy=Local.Topology keys must be valid label keys and at most 16 keys may be specified.Endpoints are chosen based on the first topology key with available backends.If this field is specified and all entries have no backends that match thetopology of the client, the service has no backends for that client andconnections should fail. The special value "*" may be used to mean "anytopology". This catch-all value, if used, only makes sense as the last valuein the list. If this is not specified or empty, no topology constraintswill be applied.
  --spec.type
    optional    string    body    type determines how the Service is exposed. Defaults to ClusterIP. Valid options are ExternalName, ClusterIP, NodePort, and LoadBalancer. "ExternalName" maps to the specified externalName. "ClusterIP" allocates a cluster-internal IP address for load-balancing to endpoints. Endpoints are determined by the selector or if that is not specified, by manual construction of an Endpoints object. If clusterIP is "None", no virtual IP is allocated and the endpoints are published as a set of endpoints rather than a stable IP. "NodePort" builds on ClusterIP and allocates a port on every node which routes to the clusterIP. "LoadBalancer" builds on NodePort and creates an external load-balancer (if supported in the current cloud) which routes to the clusterIP. More info: https://kubernetes.io/docs/concepts/services-networking/service/#publishing-services-service-types
  --status.loadBalancer.ingress.[N].hostname
    optional    string    body    Hostname is set for load-balancer ingress points that are DNSbased (typically AWS load-balancers)
  --status.loadBalancer.ingress.[N].ip
    optional    string    body    IP is set for load-balancer ingress points that are IP based(typically GCE or OpenStack load-balancers)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCI createCoreV1NamespacedService/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCI createCoreV1NamespacedService/v1 --skeleton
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
      "clusterIP": "string",
      "externalIPs": [
        {}
      ],
      "externalName": "string",
      "externalTrafficPolicy": "string",
      "healthCheckNodePort": 0,
      "ipFamily": "string",
      "loadBalancerIP": "string",
      "loadBalancerSourceRanges": [
        {}
      ],
      "ports": [
        {
          "appProtocol": "string",
          "name": "string",
          "nodePort": 0,
          "port": 0,
          "protocol": "string",
          "targetPort": "string"
        }
      ],
      "publishNotReadyAddresses": true,
      "selector": {
        "{*}": "value"
      },
      "sessionAffinity": "string",
      "sessionAffinityConfig": {
        "clientIP": {
          "timeoutSeconds": 0
        }
      },
      "topologyKeys": [
        {}
      ],
      "type": "string"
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
hcloud CCI createCoreV1NamespacedService/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
  spec.clusterIP
    string    clusterIP is the IP address of the service and is usually assigned randomly by the master. If an address is specified manually and is not in use by others, it will be allocated to the service; otherwise, creation of the service will fail. This field can not be changed through updates. Valid values are "None", empty string (""), or a valid IP address. "None" can be specified for headless services when proxying is not required. Only applies to types ClusterIP, NodePort, and LoadBalancer. Ignored if type is ExternalName. More info: https://kubernetes.io/docs/concepts/services-networking/service/#virtual-ips-and-service-proxies
  spec.externalIPs.[N]
    array<string>    externalIPs is a list of IP addresses for which nodes in thecluster will also accept traffic for this service. These IPs are not managedby Kubernetes. The user is responsible for ensuring that traffic arrivesat a node with this IP. A common example is external load-balancers thatare not part of the Kubernetes system.
  spec.externalName
    string    externalName is the external reference that kubedns or equivalentwill return as a CNAME record for this service. No proxying will be involved.Must be a valid RFC-1123 hostname (https://tools.ietf.org/html/rfc1123)and requires Type to be ExternalName.
  spec.externalTrafficPolicy
    string    externalTrafficPolicy denotes if this Service desires to routeexternal traffic to node-local or cluster-wide endpoints. "Local" preservesthe client source IP and avoids a second hop for LoadBalancer and Nodeporttype services, but risks potentially imbalanced traffic spreading. "Cluster"obscures the client source IP and may cause a second hop to another node,but should have good overall load-spreading.
  spec.healthCheckNodePort
    integer    healthCheckNodePort specifies the healthcheck nodePort for theservice. If not specified, HealthCheckNodePort is created by the serviceapi backend with the allocated nodePort. Will use user-specified nodePortvalue if specified by the client. Only effects when Type is set to LoadBalancerand ExternalTrafficPolicy is set to Local.
  spec.ipFamily
    string    ipFamily specifies whether this Service has a preference fora particular IP family (e.g. IPv4 vs. IPv6) when the IPv6DualStack featuregate is enabled. In a dual-stack cluster, you can specify ipFamily whencreating a ClusterIP Service to determine whether the controller will allocatean IPv4 or IPv6 IP for it, and you can specify ipFamily when creating aheadless Service to determine whether it will have IPv4 or IPv6 Endpoints.In either case, if you do not specify an ipFamily explicitly, it will defaultto the cluster's primary IP family. This field is part of an alpha feature,and you should not make any assumptions about its semantics other than thosedescribed above. In particular, you should not assume that it can (or cannot)be changed after creation time; that it can only have the values "IPv4"and "IPv6"; or that its current value on a given Service correctly reflectsthe current state of that Service. (For ClusterIP Services, look at clusterIPto see if the Service is IPv4 or IPv6. For headless Services, look at theendpoints, which may be dual-stack in the future. For ExternalName Services,ipFamily has no meaning, but it may be set to an irrelevant value anyway.)
  spec.loadBalancerIP
    string    Only applies to Service Type: LoadBalancer LoadBalancer will get created with the IP specified in this field. This feature depends on whether the underlying cloud-provider supports specifying the loadBalancerIP when a load balancer is created. This field will be ignored if the cloud-provider does not support the feature.
  spec.loadBalancerSourceRanges.[N]
    array<string>    If specified and supported by the platform, this will restrict traffic through the cloud-provider load-balancer will be restricted to the specified client IPs. This field will be ignored if the cloud-provider does not support the feature." More info: https://kubernetes.io/docs/tasks/access-application-cluster/configure-cloud-provider-firewall/
  spec.ports.[N].appProtocol
    string    The application protocol for this port. This field follows standardKubernetes label syntax. Un-prefixed names are reserved for IANA standardservice names (as per RFC-6335 and http://www.iana.org/assignments/service-names).Non-standard protocols should use prefixed names such as mycompany.com/my-custom-protocol.This is a beta field that is guarded by the ServiceAppProtocol feature gateand enabled by default.
  spec.ports.[N].name
    string    The name of this port within the service. This must be a DNS_LABEL.All ports within a ServiceSpec must have unique names. When consideringthe endpoints for a Service, this must match the 'name' field in the EndpointPort.Optional if only one ServicePort is defined on this service.
  spec.ports.[N].nodePort
    integer    The port on each node on which this service is exposed when type=NodePort or LoadBalancer. Usually assigned by the system. If specified, it will be allocated to the service if unused or else creation of the service will fail. Default is to auto-allocate a port if the ServiceType of this Service requires one. More info: https://kubernetes.io/docs/concepts/services-networking/service/#type-nodeport
  spec.ports.[N].port
    integer    The port that will be exposed by this service.
  spec.ports.[N].protocol
    string    The IP protocol for this port. Supports "TCP", "UDP", and "SCTP".Default is TCP.
  spec.ports.[N].targetPort
    string    IntOrString is a type that can hold an int32 or a string. When usedin JSON or YAML marshalling and unmarshalling, it produces or consumes the innertype. This allows you to have, for example, a JSON field that can accept aname or number.
  spec.publishNotReadyAddresses
    boolean    publishNotReadyAddresses indicates that any agent which dealswith endpoints for this Service should disregard any indications of ready/not-ready.The primary use case for setting this field is for a StatefulSet's HeadlessService to propagate SRV DNS records for its Pods for the purpose of peerdiscovery. The Kubernetes controllers that generate Endpoints and EndpointSliceresources for Services interpret this to mean that all endpoints are considered"ready" even if the Pods themselves are not. Agents which consume only Kubernetesgenerated endpoints through the Endpoints or EndpointSlice resources cansafely assume this behavior.
  spec.selector.{*}
    string    Route service traffic to pods with label keys and values matching this selector. If empty or not present, the service is assumed to have an external process managing its endpoints, which Kubernetes will not modify. Only applies to types ClusterIP, NodePort, and LoadBalancer. Ignored if type is ExternalName. More info: https://kubernetes.io/docs/concepts/services-networking/service/
  spec.sessionAffinity
    string    Supports "ClientIP" and "None". Used to maintain session affinity. Enable client IP based session affinity. Must be ClientIP or None. Defaults to None. More info: https://kubernetes.io/docs/concepts/services-networking/service/#virtual-ips-and-service-proxies
  spec.sessionAffinityConfig.clientIP.timeoutSeconds
    integer    timeoutSeconds specifies the seconds of ClientIP type sessionsticky time. The value must be >0 && <=86400(for 1 day) if ServiceAffinity== "ClientIP". Default value is 10800(for 3 hours).
  spec.topologyKeys.[N]
    array<string>    topologyKeys is a preference-order list of topology keys whichimplementations of services should use to preferentially sort endpointswhen accessing this Service, it can not be used at the same time as externalTrafficPolicy=Local.Topology keys must be valid label keys and at most 16 keys may be specified.Endpoints are chosen based on the first topology key with available backends.If this field is specified and all entries have no backends that match thetopology of the client, the service has no backends for that client andconnections should fail. The special value "*" may be used to mean "anytopology". This catch-all value, if used, only makes sense as the last valuein the list. If this is not specified or empty, no topology constraintswill be applied.
  spec.type
    string    type determines how the Service is exposed. Defaults to ClusterIP. Valid options are ExternalName, ClusterIP, NodePort, and LoadBalancer. "ExternalName" maps to the specified externalName. "ClusterIP" allocates a cluster-internal IP address for load-balancing to endpoints. Endpoints are determined by the selector or if that is not specified, by manual construction of an Endpoints object. If clusterIP is "None", no virtual IP is allocated and the endpoints are published as a set of endpoints rather than a stable IP. "NodePort" builds on ClusterIP and allocates a port on every node which routes to the clusterIP. "LoadBalancer" builds on NodePort and creates an external load-balancer (if supported in the current cloud) which routes to the clusterIP. More info: https://kubernetes.io/docs/concepts/services-networking/service/#publishing-services-service-types
  status.loadBalancer.ingress.[N].hostname
    string    Hostname is set for load-balancer ingress points that are DNSbased (typically AWS load-balancers)
  status.loadBalancer.ingress.[N].ip
    string    IP is set for load-balancer ingress points that are IP based(typically GCE or OpenStack load-balancers)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "v1",
  "kind": "Service",
  "metadata": {
    "creationTimestamp": "2018-09-04T00:45:36Z",
    "labels": {
      "app": "redis"
    },
    "name": "redis",
    "namespace": "namespace-test",
    "resourceVersion": "5146412",
    "selfLink": "/api/v1/namespaces/namespace-test/services/redis",
    "uid": "d6a1ce79-afdb-11e8-b6ef-f898ef6c78b4"
  },
  "spec": {
    "clusterIP": "10.247.212.210",
    "ports": [
      {
        "name": "service0",
        "port": 8080,
        "protocol": "TCP",
        "targetPort": 80
      }
    ],
    "selector": {
      "app": "redis"
    },
    "sessionAffinity": "None",
    "type": "ClusterIP"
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
    "clusterIP": "string",
    "externalIPs": [
      "string"
    ],
    "externalName": "string",
    "externalTrafficPolicy": "string",
    "healthCheckNodePort": 0,
    "ipFamily": "string",
    "loadBalancerIP": "string",
    "loadBalancerSourceRanges": [
      "string"
    ],
    "ports": [
      {
        "appProtocol": "string",
        "name": "string",
        "nodePort": 0,
        "port": 0,
        "protocol": "string",
        "targetPort": "string"
      }
    ],
    "publishNotReadyAddresses": true,
    "selector": {
      "{*}": "string"
    },
    "sessionAffinity": "string",
    "sessionAffinityConfig": {
      "clientIP": {
        "timeoutSeconds": 0
      }
    },
    "topologyKeys": [
      "string"
    ],
    "type": "string"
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
    "clusterIP": "string",
    "externalIPs": [
      "string"
    ],
    "externalName": "string",
    "externalTrafficPolicy": "string",
    "healthCheckNodePort": 0,
    "ipFamily": "string",
    "loadBalancerIP": "string",
    "loadBalancerSourceRanges": [
      "string"
    ],
    "ports": [
      {
        "appProtocol": "string",
        "name": "string",
        "nodePort": 0,
        "port": 0,
        "protocol": "string",
        "targetPort": "string"
      }
    ],
    "publishNotReadyAddresses": true,
    "selector": {
      "{*}": "string"
    },
    "sessionAffinity": "string",
    "sessionAffinityConfig": {
      "clientIP": {
        "timeoutSeconds": 0
      }
    },
    "topologyKeys": [
      "string"
    ],
    "type": "string"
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
