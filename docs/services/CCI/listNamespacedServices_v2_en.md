# listNamespacedServices

This API is used to query details about all services in a specified namespace.

- Service: CCI (CCI)
- API Version: v2
- Request: `GET /apis/cci/v2/namespaces/{{namespace}}/services`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --namespace
    required    string    path    object name and auth scope, such as for teams and projects
```

## Examples

```bash
hcloud CCI listNamespacedServices/v2 --cli-profile=profileName --namespace=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  apiVersion
    string    APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources
  items.[N].apiVersion
    string    APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources
  items.[N].kind
    string    Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  items.[N].metadata.annotations.{*}
    string    Annotations is an unstructured key value map stored with a resource that may be set by external tools to store and retrieve arbitrary metadata. They are not queryable and should be preserved when modifying objects. Here is the support annotations of CCI: [[CCI Service Annotations](https://support.huaweicloud.com/usermanual-cci2/cci_01_0131.html)](tag:hws)[[CCI Service Annotations](https://support.huaweicloud.com/intl/zh-cn/usermanual-cci2/cci_01_0131.html)](tag:hws_hk)[[CCI Service Annotations](https://support.huaweicloud.com/eu/usermanual-cci2/cci_01_0131.html)](tag:hws_eu). More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/annotations
  items.[N].metadata.creationTimestamp
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  items.[N].metadata.deletionGracePeriodSeconds
    integer    Number of seconds allowed for this object to gracefully terminate before it will be removed from the system. Only set when deletionTimestamp is also set. May only be shortened. Read-only.
  items.[N].metadata.deletionTimestamp
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  items.[N].metadata.finalizers.[N]
    array<string>    Must be empty before the object is deleted from the registry. Each entry is an identifier for the responsible component that will remove the entry from the list. If the deletionTimestamp of the object is non-nil, entries in this list can only be removed. Finalizers may be processed and removed in any order.  Order is NOT enforced because it introduces significant risk of stuck finalizers. finalizers is a shared field, any actor with permission can reorder it. If the finalizer list is processed in order, then this can lead to a situation in which the component responsible for the first finalizer in the list is waiting for a signal (field value, external system, or other) produced by a component responsible for a finalizer later in the list, resulting in a deadlock. Without enforced ordering finalizers are free to order amongst themselves and are not vulnerable to ordering changes in the list.
  items.[N].metadata.generateName
    string    GenerateName is an optional prefix, used by the server, to generate a unique name ONLY IF the Name field has not been provided. If this field is used, the name returned to the client will be different than the name passed. This value will also be combined with a unique suffix. The provided value has the same validation rules as the Name field, and may be truncated by the length of the suffix required to make the value unique on the server.
    
    If this field is specified and the generated name exists, the server will return a 409.
    
    Applied only if Name is not specified. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#idempotency
  items.[N].metadata.generation
    integer    A sequence number representing a specific generation of the desired state. Populated by the system. Read-only.
  items.[N].metadata.labels.{*}
    string    Map of string keys and values that can be used to organize and categorize (scope and select) objects. May match selectors of replication controllers and services. More info: http://kubernetes.io/docs/user-guide/labels
  items.[N].metadata.name
    string    Name must be unique within a namespace. Is required when creating resources, although some resources may allow a client to request the generation of an appropriate name automatically. Name is primarily intended for creation idempotence and configuration definition. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/identifiers#names
  items.[N].metadata.namespace
    string    Namespace defines the space within which each name must be unique. An empty namespace is equivalent to the "default" namespace, but "default" is the canonical representation. Not all objects are required to be scoped to a namespace - the value of this field for those objects will be empty.
    
    Must be a DNS_LABEL. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/namespaces
  items.[N].metadata.ownerReferences.[N].apiVersion
    string    API version of the referent.
  items.[N].metadata.ownerReferences.[N].blockOwnerDeletion
    boolean    If true, AND if the owner has the "foregroundDeletion" finalizer, then the owner cannot be deleted from the key-value store until this reference is removed. See https://kubernetes.io/docs/concepts/architecture/garbage-collection/#foreground-deletion for how the garbage collector interacts with this field and enforces the foreground deletion. Defaults to false. To set this field, a user needs "delete" permission of the owner, otherwise 422 (Unprocessable Entity) will be returned.
  items.[N].metadata.ownerReferences.[N].controller
    boolean    If true, this reference points to the managing controller.
  items.[N].metadata.ownerReferences.[N].kind
    string    Kind of the referent. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  items.[N].metadata.ownerReferences.[N].name
    string    Name of the referent. More info: http://kubernetes.io/docs/user-guide/identifiers#names
  items.[N].metadata.ownerReferences.[N].uid
    string    UID of the referent. More info: http://kubernetes.io/docs/user-guide/identifiers#uids
  items.[N].metadata.resourceVersion
    string    An opaque value that represents the internal version of this object that can be used by clients to determine when objects have changed. May be used for optimistic concurrency, change detection, and the watch operation on a resource or set of resources. Clients must treat these values as opaque and passed unmodified back to the server. They may only be valid for a particular resource or set of resources.
    
    Populated by the system. Read-only. Value must be treated as opaque by clients and . More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#concurrency-control-and-consistency
  items.[N].metadata.selfLink
    string    Deprecated: selfLink is a legacy read-only field that is no longer populated by the system.
  items.[N].metadata.uid
    string    UID is the unique in time and space value for this object. It is typically generated by the server on successful creation of a resource and is not allowed to change on PUT operations.
    
    Populated by the system. Read-only. More info: http://kubernetes.io/docs/user-guide/identifiers#uids
  items.[N].spec.ports.[N].name
    string    The name of this port within the service. This must be a DNS_LABEL. All ports within a ServiceSpec must have unique names. When considering the endpoints for a Service, this must match the 'name' field in the EndpointPort. Optional if only one ServicePort is defined on this service. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  items.[N].spec.ports.[N].port
    integer    The port that will be exposed by this service. Port must be in the range 1 to 65535.
  items.[N].spec.ports.[N].protocol
    string    The IP protocol for this port. Supports "TCP", "UDP", and "SCTP". Default is TCP.
    
    Possible enum values:
     - `"SCTP"` is the SCTP protocol.
     - `"TCP"` is the TCP protocol.
     - `"UDP"` is the UDP protocol.
  items.[N].spec.ports.[N].targetPort
    integer    Number or name of the port to access on the pods targeted by the service. Number must be in the range 1 to 65535. Name must be an IANA_SVC_NAME. If this is a string, it will be looked up as a named port in the target Pod's container ports. If this is not specified, the value of the 'port' field is used (an identity map). This field should be omitted or set equal to the 'port' field. More info: https://kubernetes.io/docs/concepts/services-networking/service/#defining-a-service
  items.[N].spec.selector.{*}
    string    Route service traffic to pods with label keys and values matching this selector. If empty or not present, the service is assumed to have an external process managing its endpoints, which Kubernetes will not modify. Only applies to types LoadBalancer. Ignored if type is ExternalName. The valid key or value must be an empty string or consist of alphanumeric characters, '-', '_' or '.', start and end with an alphanumeric character, and length cannot exceed 63. The key can be separated by a prefix with a '/', and the prefix must complies with the definition of DNS_SUBDOMAIN in RFC 1123. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/labels/#label-selectors
  items.[N].spec.sessionAffinity
    string    Supports "ClientIP" and "None". Used to maintain session affinity. Enable client IP based session affinity. Must be ClientIP or None. Defaults to None. More info: https://kubernetes.io/docs/concepts/services-networking/service/#virtual-ips-and-service-proxies
    
    Possible enum values:
     - `"ClientIP"` is the Client IP based.
     - `"None"` - no session affinity.
  items.[N].spec.sessionAffinityConfig.clientIP.timeoutSeconds
    integer    timeoutSeconds specifies the seconds of ClientIP type session sticky time. The value must be >0 && <=86400(for 1 day) if ServiceAffinity == "ClientIP". Default value is 10800(for 3 hours).
  items.[N].spec.type
    string    type determines how the Service is exposed. Valid option is LoadBalancer. "LoadBalancer" builds on NodePort and creates an external load-balancer (if supported in the current cloud) which routes to the same endpoints as the clusterIP. - `"LoadBalancer"` means a service will be exposed via an external load balancer (if the cloud provider supports it).
  items.[N].status.conditions.[N].lastTransitionTime
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  items.[N].status.conditions.[N].message
    string    message is a human readable message indicating details about the transition. This may be an empty string.
  items.[N].status.conditions.[N].observedGeneration
    integer    observedGeneration represents the .metadata.generation that the condition was set based upon. For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date with respect to the current state of the instance.
  items.[N].status.conditions.[N].reason
    string    reason contains a programmatic identifier indicating the reason for the condition's last transition. Producers of specific condition types may define expected values and meanings for this field, and whether the values are considered a guaranteed API. The value should be a CamelCase string. This field may not be empty.
  items.[N].status.conditions.[N].status
    string    status of the condition, one of True, False, Unknown.
  items.[N].status.conditions.[N].type
    string    type of condition in CamelCase or in foo.example.com/CamelCase.
  items.[N].status.loadBalancer.ingress.[N].ip
    string    IP is set for load-balancer ingress points that are IP based (typically GCE or OpenStack load-balancers)
  items.[N].status.loadBalancer.ingress.[N].ports.[N].error
    string    Error is to record the problem with the service port The format of the error shall comply with the following rules: - built-in error values shall be specified in this file and those shall use
      CamelCase names
    - cloud provider specific error values must have names that comply with the
      format foo.example.com/CamelCase.
  items.[N].status.loadBalancer.ingress.[N].ports.[N].port
    integer    Port is the port number of the service port of which status is recorded here
  items.[N].status.loadBalancer.ingress.[N].ports.[N].protocol
    string    Protocol is the protocol of the service port of which status is recorded here The supported values are: "TCP", "UDP", "SCTP"
    
    Possible enum values:
     - `"SCTP"` is the SCTP protocol.
     - `"TCP"` is the TCP protocol.
     - `"UDP"` is the UDP protocol.
  kind
    string    Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  metadata.continue
    string    continue may be set if the user set a limit on the number of items returned, and indicates that the server has more data available. The value is opaque and may be used to issue another request to the endpoint that served this list to retrieve the next set of available objects. Continuing a consistent list may not be possible if the server configuration has changed or more than a few minutes have passed. The resourceVersion field returned when using this continue value will be identical to the value in the first response, unless you have received this token from an error message.
  metadata.remainingItemCount
    integer    remainingItemCount is the number of subsequent items in the list which are not included in this list response. If the list request contained label or field selectors, then the number of remaining items is unknown and the field will be left unset and omitted during serialization. If the list is complete (either because it is not chunking or because this is the last chunk), then there are no more remaining items and this field will be left unset and omitted during serialization. Servers older than v1.15 do not set this field. The intended use of the remainingItemCount is *estimating* the size of a collection. Clients should not rely on the remainingItemCount to be set or to be exact.
  metadata.resourceVersion
    string    String that identifies the server's internal version of this object that can be used by clients to determine when objects have changed. Value must be treated as opaque by clients and passed unmodified back to the server. Populated by the system. Read-only. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#concurrency-control-and-consistency
  metadata.selfLink
    string    Deprecated: selfLink is a legacy read-only field that is no longer populated by the system.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "cci/v2",
  "items": [
    {
      "metadata": {
        "annotations": {
          "kubernetes.io/elb.class": "elb",
          "kubernetes.io/elb.id": "3b3e529a-02af-4851-8cf4-23db351b320e",
          "tenant.cci.io/tenant-id": "08a2*************************c03",
          "tenant.kubernetes.io/domain-id": "08a*************************ee60",
          "tenant.kubernetes.io/project-id": "08a2*************************c03"
        },
        "creationTimestamp": "2025-12-15T11:37:06Z",
        "finalizers": [
          "service.kubernetes.io/load-balancer-cleanup"
        ],
        "labels": {
          "tenant.kubernetes.io/project-id": "08a2*************************c03"
        },
        "name": "service-example",
        "namespace": "test",
        "resourceVersion": "89444318",
        "uid": "24a3deab-75a4-4c0e-b2fa-f8b5833bf79a"
      },
      "spec": {
        "ports": [
          {
            "name": "service-example-port",
            "port": 80,
            "protocol": "TCP",
            "targetPort": 8080
          }
        ],
        "selector": {
          "app": "service-example"
        },
        "sessionAffinity": "None",
        "type": "LoadBalancer"
      },
      "status": {
        "loadBalancer": {
          "ingress": [
            {
              "ip": "10.248.12.196"
            }
          ]
        }
      }
    }
  ],
  "kind": "ServiceList",
  "metadata": {
    "resourceVersion": "90647698"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
