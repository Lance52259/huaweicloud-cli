# createNamespacedDeployment

This API is used to create a Deployment.

- Service: CCI (CCI)
- API Version: v2
- Request: `POST /apis/cci/v2/namespaces/{{namespace}}/deployments`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --namespace
    required    string    path    object name and auth scope, such as for teams and projects
  --apiVersion
    optional    string    body    APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources
  --kind
    optional    string    body    Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  --metadata.annotations.{*}
    optional    string    body    Annotations is an unstructured key value map stored with a resource that may be set by external tools to store and retrieve arbitrary metadata. They are not queryable and should be preserved when modifying objects. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/annotations
  --metadata.generateName
    optional    string    body    GenerateName is an optional prefix, used by the server, to generate a unique name ONLY IF the Name field has not been provided. If this field is used, the name returned to the client will be different than the name passed. This value will also be combined with a unique suffix. The provided value has the same validation rules as the Name field, and may be truncated by the length of the suffix required to make the value unique on the server.
    
    If this field is specified and the generated name exists, the server will return a 409.
    
    Applied only if Name is not specified. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#idempotency
  --metadata.labels.{*}
    optional    string    body    Map of string keys and values that can be used to organize and categorize (scope and select) objects. May match selectors of replication controllers and services. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/labels
  --metadata.name
    optional    string    body    Name must be unique within a namespace. Is required when creating resources, although some resources may allow a client to request the generation of an appropriate name automatically. Name is primarily intended for creation idempotence and configuration definition. Cannot be updated. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names#names
  --metadata.namespace
    optional    string    body    Namespace defines the space within which each name must be unique. An empty namespace is equivalent to the "default" namespace, but "default" is the canonical representation. Not all objects are required to be scoped to a namespace - the value of this field for those objects will be empty.
    
    Must be a DNS_LABEL. Cannot be updated. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/namespaces
  --spec.replicas
    optional    integer    body    Number of desired pods. This is a pointer to distinguish between explicit zero and not specified. Defaults to 1.
  --spec.selector.matchExpressions.[N].key
    optional    string    body    key is the label key that the selector applies to.
  --spec.selector.matchExpressions.[N].operator
    optional    string    body    operator represents a key's relationship to a set of values. Valid operators are In, NotIn, Exists and DoesNotExist.
  --spec.selector.matchExpressions.[N].values.[N]
    optional    array<string>    body    values is an array of string values. If the operator is In or NotIn, the values array must be non-empty. If the operator is Exists or DoesNotExist, the values array must be empty. This array is replaced during a strategic merge patch.
  --spec.selector.matchLabels.{*}
    optional    string    body    matchLabels is a map of {key,value} pairs. A single {key,value} in the matchLabels map is equivalent to an element of matchExpressions, whose key field is "key", the operator is "In", and the values array contains only "value". The requirements are ANDed.
  --spec.strategy.rollingUpdate.maxSurge
    optional    string    body    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  --spec.strategy.rollingUpdate.maxUnavailable
    optional    string    body    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  --spec.strategy.type
    optional    string    body    Type of deployment. Can be "Recreate" or "RollingUpdate". Default is RollingUpdate.
    
    Possible enum values:
     - `"Recreate"` Kill all existing pods before creating new ones.
     - `"RollingUpdate"` Replace the old ReplicaSets by new one using rolling update i.e gradually scale down the old ReplicaSets and scale up the new one.
  --spec.template.metadata.annotations.{*}
    optional    string    body    Annotations is an unstructured key value map stored with a resource that may be set by external tools to store and retrieve arbitrary metadata. They are not queryable and should be preserved when modifying objects. More info: http://kubernetes.io/docs/user-guide/annotations
  --spec.template.metadata.creationTimestamp
    optional    string    body    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  --spec.template.metadata.deletionGracePeriodSeconds
    optional    integer    body    Number of seconds allowed for this object to gracefully terminate before it will be removed from the system. Only set when deletionTimestamp is also set. May only be shortened. Read-only.
  --spec.template.metadata.deletionTimestamp
    optional    string    body    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  --spec.template.metadata.finalizers.[N]
    optional    array<string>    body    Must be empty before the object is deleted from the registry. Each entry is an identifier for the responsible component that will remove the entry from the list. If the deletionTimestamp of the object is non-nil, entries in this list can only be removed. Finalizers may be processed and removed in any order.  Order is NOT enforced because it introduces significant risk of stuck finalizers. finalizers is a shared field, any actor with permission can reorder it. If the finalizer list is processed in order, then this can lead to a situation in which the component responsible for the first finalizer in the list is waiting for a signal (field value, external system, or other) produced by a component responsible for a finalizer later in the list, resulting in a deadlock. Without enforced ordering finalizers are free to order amongst themselves and are not vulnerable to ordering changes in the list.
  --spec.template.metadata.generateName
    optional    string    body    GenerateName is an optional prefix, used by the server, to generate a unique name ONLY IF the Name field has not been provided. If this field is used, the name returned to the client will be different than the name passed. This value will also be combined with a unique suffix. The provided value has the same validation rules as the Name field, and may be truncated by the length of the suffix required to make the value unique on the server.
    
    If this field is specified and the generated name exists, the server will return a 409.
    
    Applied only if Name is not specified. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#idempotency
  --spec.template.metadata.generation
    optional    integer    body    A sequence number representing a specific generation of the desired state. Populated by the system. Read-only.
  --spec.template.metadata.labels.{*}
    optional    string    body    Map of string keys and values that can be used to organize and categorize (scope and select) objects. May match selectors of replication controllers and services. More info: http://kubernetes.io/docs/user-guide/labels
  --spec.template.metadata.name
    optional    string    body    Name must be unique within a namespace. Is required when creating resources, although some resources may allow a client to request the generation of an appropriate name automatically. Name is primarily intended for creation idempotence and configuration definition. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/identifiers#names
  --spec.template.metadata.namespace
    optional    string    body    Namespace defines the space within which each name must be unique. An empty namespace is equivalent to the "default" namespace, but "default" is the canonical representation. Not all objects are required to be scoped to a namespace - the value of this field for those objects will be empty.
    
    Must be a DNS_LABEL. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/namespaces
  --spec.template.metadata.ownerReferences.[N].apiVersion
    optional    string    body    API version of the referent.
  --spec.template.metadata.ownerReferences.[N].blockOwnerDeletion
    optional    boolean    body    If true, AND if the owner has the "foregroundDeletion" finalizer, then the owner cannot be deleted from the key-value store until this reference is removed. See https://kubernetes.io/docs/concepts/architecture/garbage-collection/#foreground-deletion for how the garbage collector interacts with this field and enforces the foreground deletion. Defaults to false. To set this field, a user needs "delete" permission of the owner, otherwise 422 (Unprocessable Entity) will be returned.
  --spec.template.metadata.ownerReferences.[N].controller
    optional    boolean    body    If true, this reference points to the managing controller.
  --spec.template.metadata.ownerReferences.[N].kind
    optional    string    body    Kind of the referent. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  --spec.template.metadata.ownerReferences.[N].name
    optional    string    body    Name of the referent. More info: http://kubernetes.io/docs/user-guide/identifiers#names
  --spec.template.metadata.ownerReferences.[N].uid
    optional    string    body    UID of the referent. More info: http://kubernetes.io/docs/user-guide/identifiers#uids
  --spec.template.metadata.resourceVersion
    optional    string    body    An opaque value that represents the internal version of this object that can be used by clients to determine when objects have changed. May be used for optimistic concurrency, change detection, and the watch operation on a resource or set of resources. Clients must treat these values as opaque and passed unmodified back to the server. They may only be valid for a particular resource or set of resources.
    
    Populated by the system. Read-only. Value must be treated as opaque by clients and . More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#concurrency-control-and-consistency
  --spec.template.metadata.selfLink
    optional    string    body    Deprecated: selfLink is a legacy read-only field that is no longer populated by the system.
  --spec.template.metadata.uid
    optional    string    body    UID is the unique in time and space value for this object. It is typically generated by the server on successful creation of a resource and is not allowed to change on PUT operations.
    
    Populated by the system. Read-only. More info: http://kubernetes.io/docs/user-guide/identifiers#uids
  --spec.template.spec.activeDeadlineSeconds
    optional    integer    body    Optional duration in seconds the pod may be active on the node relative to StartTime before the system will actively try to mark it failed and kill associated containers. Value must be a positive integer. This field is not applicable for Pods managed by a Deployment.
  --spec.template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.[N].matchExpressions.[N].key
    optional    string    body    The label key that the selector applies to. Only 'topology.kubernetes.io/zone', 'topology.kubernetes.io/region', 'failure-domain.beta.kubernetes.io/zone' and 'failure-domain.beta.kubernetes.io/region' are supported. If other keys are used, the affinity will be left empty
  --spec.template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.[N].matchExpressions.[N].operator
    optional    string    body    Represents a key's relationship to a set of values. Valid operators are In, NotIn, Exists, DoesNotExist. Gt, and Lt.
    
    Possible enum values:
     - `"DoesNotExist"`
     - `"Exists"`
     - `"Gt"`
     - `"In"`
     - `"Lt"`
     - `"NotIn"`
  --spec.template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.[N].matchExpressions.[N].values.[N]
    optional    array<string>    body    An array of string values. If the operator is In or NotIn, the values array must be non-empty. If the operator is Exists or DoesNotExist, the values array must be empty. If the operator is Gt or Lt, the values array must have a single element, which will be interpreted as an integer. This array is replaced during a strategic merge patch.
  --spec.template.spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchExpressions.[N].key
    optional    string    body    key is the label key that the selector applies to.
  --spec.template.spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchExpressions.[N].operator
    optional    string    body    operator represents a key's relationship to a set of values. Valid operators are In, NotIn, Exists and DoesNotExist.
  --spec.template.spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchExpressions.[N].values.[N]
    optional    array<string>    body    values is an array of string values. If the operator is In or NotIn, the values array must be non-empty. If the operator is Exists or DoesNotExist, the values array must be empty. This array is replaced during a strategic merge patch.
  --spec.template.spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchLabels.{*}
    optional    string    body    matchLabels is a map of {key,value} pairs. A single {key,value} in the matchLabels map is equivalent to an element of matchExpressions, whose key field is "key", the operator is "In", and the values array contains only "value". The requirements are ANDed.
  --spec.template.spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.namespaces.[N]
    optional    array<string>    body    namespaces specifies a static list of namespace names that the term applies to. The term is applied to the union of the namespaces listed in this field and the ones selected by namespaceSelector. null or empty namespaces list and null namespaceSelector means "this pod's namespace".
  --spec.template.spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.topologyKey
    optional    string    body    This pod should be co-located (affinity) or not co-located (anti-affinity) with the pods matching the labelSelector in the specified namespaces, where co-located is defined as running on a node whose value of the label with key topologyKey matches that of any node on which any of the selected pods is running. Empty topologyKey is not allowed.
  --spec.template.spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].weight
    optional    integer    body    weight associated with matching the corresponding podAffinityTerm, in the range 1-100.
  --spec.template.spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchExpressions.[N].key
    optional    string    body    key is the label key that the selector applies to.
  --spec.template.spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchExpressions.[N].operator
    optional    string    body    operator represents a key's relationship to a set of values. Valid operators are In, NotIn, Exists and DoesNotExist.
  --spec.template.spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchExpressions.[N].values.[N]
    optional    array<string>    body    values is an array of string values. If the operator is In or NotIn, the values array must be non-empty. If the operator is Exists or DoesNotExist, the values array must be empty. This array is replaced during a strategic merge patch.
  --spec.template.spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchLabels.{*}
    optional    string    body    matchLabels is a map of {key,value} pairs. A single {key,value} in the matchLabels map is equivalent to an element of matchExpressions, whose key field is "key", the operator is "In", and the values array contains only "value". The requirements are ANDed.
  --spec.template.spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].namespaces.[N]
    optional    array<string>    body    namespaces specifies a static list of namespace names that the term applies to. The term is applied to the union of the namespaces listed in this field and the ones selected by namespaceSelector. null or empty namespaces list and null namespaceSelector means "this pod's namespace".
  --spec.template.spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].topologyKey
    optional    string    body    This pod should be co-located (affinity) or not co-located (anti-affinity) with the pods matching the labelSelector in the specified namespaces, where co-located is defined as running on a node whose value of the label with key topologyKey matches that of any node on which any of the selected pods is running. Empty topologyKey is not allowed.
  --spec.template.spec.containers.[N].args.[N]
    optional    array<string>    body    Arguments to the entrypoint. The container image's CMD is used if this is not provided. Variable references $(VAR_NAME) are expanded using the container's environment. If a variable cannot be resolved, the reference in the input string will be unchanged. Double $$ are reduced to a single $, which allows for escaping the $(VAR_NAME) syntax: i.e. "$$(VAR_NAME)" will produce the string literal "$(VAR_NAME)". Escaped references will never be expanded, regardless of whether the variable exists or not. Cannot be updated. More info: https://kubernetes.io/docs/tasks/inject-data-application/define-command-argument-container/#running-a-command-in-a-shell
  --spec.template.spec.containers.[N].command.[N]
    optional    array<string>    body    Entrypoint array. Not executed within a shell. The container image's ENTRYPOINT is used if this is not provided. Variable references $(VAR_NAME) are expanded using the container's environment. If a variable cannot be resolved, the reference in the input string will be unchanged. Double $$ are reduced to a single $, which allows for escaping the $(VAR_NAME) syntax: i.e. "$$(VAR_NAME)" will produce the string literal "$(VAR_NAME)". Escaped references will never be expanded, regardless of whether the variable exists or not. Cannot be updated. More info: https://kubernetes.io/docs/tasks/inject-data-application/define-command-argument-container/#running-a-command-in-a-shell
  --spec.template.spec.containers.[N].env.[N].name
    optional    string    body    Name of the environment variable. Must be a C_IDENTIFIER. If the name is duplicated, the later value will overwrite the earlier value. A valid environment variable name must consist of alphabetic characters, digits, '_', '-', or '.', and must not start with a digit
  --spec.template.spec.containers.[N].env.[N].value
    optional    string    body    Variable references $(VAR_NAME) are expanded using the previously defined environment variables in the container and any service environment variables. If a variable cannot be resolved, the reference in the input string will be unchanged. Double $$ are reduced to a single $, which allows for escaping the $(VAR_NAME) syntax: i.e. "$$(VAR_NAME)" will produce the string literal "$(VAR_NAME)". Escaped references will never be expanded, regardless of whether the variable exists or not. Defaults to "".
  --spec.template.spec.containers.[N].env.[N].valueFrom.configMapKeyRef.key
    optional    string    body    The key to select. A valid config key must consist of alphanumeric characters, '-', '_' or '.', and length cannot exceed 253
  --spec.template.spec.containers.[N].env.[N].valueFrom.configMapKeyRef.name
    optional    string    body    Name of the referent. Complies with the definition of DNS_SUBDOMAIN in RFC 1123. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  --spec.template.spec.containers.[N].env.[N].valueFrom.configMapKeyRef.optional
    optional    boolean    body    Specify whether the ConfigMap or its key must be defined
  --spec.template.spec.containers.[N].env.[N].valueFrom.fieldRef.apiVersion
    optional    string    body    Version of the schema the FieldPath is written in terms of, defaults to "v1". Only "v1" is supported currently
  --spec.template.spec.containers.[N].env.[N].valueFrom.fieldRef.fieldPath
    optional    string    body    Path of the field to select in the specified API version. Only annotations, labels, uid, name and namespace are supported.
  --spec.template.spec.containers.[N].env.[N].valueFrom.resourceFieldRef.containerName
    optional    string    body    Container name: required for volumes, optional for env vars
  --spec.template.spec.containers.[N].env.[N].valueFrom.resourceFieldRef.divisor
    optional    string    body    Specifies the output format of the exposed resources, defaults to "1". If divisor is set to zero or is not set, the configuration is displayed as zero, but actually still use the default "1". More info: https://kubernetes.io/docs/reference/kubernetes-api/common-definitions/quantity/#Quantity
  --spec.template.spec.containers.[N].env.[N].valueFrom.resourceFieldRef.resource
    optional    string    body    Required: resource to select, only resources limits and requests (limits.cpu, limits.memory, requests.cpu and requests.memory) are currently supported.
  --spec.template.spec.containers.[N].env.[N].valueFrom.secretKeyRef.key
    optional    string    body    The key of the secret to select from.  Must be a valid secret key which consist of alphanumeric characters, '-', '_' or '.', and length cannot exceed 253
  --spec.template.spec.containers.[N].env.[N].valueFrom.secretKeyRef.name
    optional    string    body    Name of the referent. Complies with the definition of DNS_SUBDOMAIN in RFC 1123. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  --spec.template.spec.containers.[N].env.[N].valueFrom.secretKeyRef.optional
    optional    boolean    body    Specify whether the Secret or its key must be defined
  --spec.template.spec.containers.[N].envFrom.[N].configMapRef.name
    optional    string    body    Name of the referent. Complies with the definition of DNS_SUBDOMAIN in RFC 1123. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  --spec.template.spec.containers.[N].envFrom.[N].configMapRef.optional
    optional    boolean    body    Specify whether the ConfigMap must be defined
  --spec.template.spec.containers.[N].envFrom.[N].prefix
    optional    string    body    An optional identifier to prepend to each key in the ConfigMap or Secret. Must be a C_IDENTIFIER. A valid environment variable name must consist of alphabetic characters, digits, '_', '-', or '.', and must not start with a digit
  --spec.template.spec.containers.[N].envFrom.[N].secretRef.name
    optional    string    body    Name of the referent. Complies with the definition of DNS_SUBDOMAIN in RFC 1123. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  --spec.template.spec.containers.[N].envFrom.[N].secretRef.optional
    optional    boolean    body    Specify whether the Secret must be defined
  --spec.template.spec.containers.[N].image
    optional    string    body    Container image name. More info: https://kubernetes.io/docs/concepts/containers/images This field is optional to allow higher level config management to default or override container images in workload controllers like Deployments and StatefulSets.
  --spec.template.spec.containers.[N].lifecycle.postStart.exec.command.[N]
    optional    array<string>    body    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  --spec.template.spec.containers.[N].lifecycle.postStart.httpGet.host
    optional    string    body    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  --spec.template.spec.containers.[N].lifecycle.postStart.httpGet.httpHeaders.[N].name
    optional    string    body    The header field name
  --spec.template.spec.containers.[N].lifecycle.postStart.httpGet.httpHeaders.[N].value
    optional    string    body    The header field value
  --spec.template.spec.containers.[N].lifecycle.postStart.httpGet.path
    optional    string    body    Path to access on the HTTP server.
  --spec.template.spec.containers.[N].lifecycle.postStart.httpGet.port
    optional    string    body    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  --spec.template.spec.containers.[N].lifecycle.postStart.httpGet.scheme
    optional    string    body    Scheme to use for connecting to the host. Defaults to HTTP.
    
    Possible enum values:
     - `"HTTP"` means that the scheme used will be http://
     - `"HTTPS"` means that the scheme used will be https://
  --spec.template.spec.containers.[N].lifecycle.preStop.exec.command.[N]
    optional    array<string>    body    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  --spec.template.spec.containers.[N].lifecycle.preStop.httpGet.host
    optional    string    body    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  --spec.template.spec.containers.[N].lifecycle.preStop.httpGet.httpHeaders.[N].name
    optional    string    body    The header field name
  --spec.template.spec.containers.[N].lifecycle.preStop.httpGet.httpHeaders.[N].value
    optional    string    body    The header field value
  --spec.template.spec.containers.[N].lifecycle.preStop.httpGet.path
    optional    string    body    Path to access on the HTTP server.
  --spec.template.spec.containers.[N].lifecycle.preStop.httpGet.port
    optional    string    body    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  --spec.template.spec.containers.[N].lifecycle.preStop.httpGet.scheme
    optional    string    body    Scheme to use for connecting to the host. Defaults to HTTP.
    
    Possible enum values:
     - `"HTTP"` means that the scheme used will be http://
     - `"HTTPS"` means that the scheme used will be https://
  --spec.template.spec.containers.[N].livenessProbe.exec.command.[N]
    optional    array<string>    body    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  --spec.template.spec.containers.[N].livenessProbe.failureThreshold
    optional    integer    body    Minimum consecutive failures for the probe to be considered failed after having succeeded. Defaults to 3. Minimum value is 1.
  --spec.template.spec.containers.[N].livenessProbe.httpGet.host
    optional    string    body    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  --spec.template.spec.containers.[N].livenessProbe.httpGet.httpHeaders.[N].name
    optional    string    body    The header field name
  --spec.template.spec.containers.[N].livenessProbe.httpGet.httpHeaders.[N].value
    optional    string    body    The header field value
  --spec.template.spec.containers.[N].livenessProbe.httpGet.path
    optional    string    body    Path to access on the HTTP server.
  --spec.template.spec.containers.[N].livenessProbe.httpGet.port
    optional    string    body    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  --spec.template.spec.containers.[N].livenessProbe.httpGet.scheme
    optional    string    body    Scheme to use for connecting to the host. Defaults to HTTP.
    
    Possible enum values:
     - `"HTTP"` means that the scheme used will be http://
     - `"HTTPS"` means that the scheme used will be https://
  --spec.template.spec.containers.[N].livenessProbe.initialDelaySeconds
    optional    integer    body    Number of seconds after the container has started before liveness probes are initiated. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  --spec.template.spec.containers.[N].livenessProbe.periodSeconds
    optional    integer    body    How often (in seconds) to perform the probe. Default to 10 seconds. Minimum value is 1.
  --spec.template.spec.containers.[N].livenessProbe.successThreshold
    optional    integer    body    Minimum consecutive successes for the probe to be considered successful after having failed. Defaults to 1. Must be 1 for liveness and startup. Minimum value is 1.
  --spec.template.spec.containers.[N].livenessProbe.tcpSocket.host
    optional    string    body    Optional: Host name to connect to, defaults to the pod IP.
  --spec.template.spec.containers.[N].livenessProbe.tcpSocket.port
    optional    string    body    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  --spec.template.spec.containers.[N].livenessProbe.timeoutSeconds
    optional    integer    body    Number of seconds after which the probe times out. Defaults to 1 second. Minimum value is 1. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  --spec.template.spec.containers.[N].name
    optional    string    body    Name of the container specified as a DNS_LABEL. Each container in a pod must have a unique name (DNS_LABEL). Cannot be updated.
  --spec.template.spec.containers.[N].ports.[N].containerPort
    optional    integer    body    Number of port to expose on the pod's IP address. This must be a valid port number, 0 < x < 65536.
  --spec.template.spec.containers.[N].ports.[N].name
    optional    string    body    If specified, this must be an IANA_SVC_NAME and unique within the pod. Each named port in a pod must have a unique name. Name for the port that can be referred to by services. Complies with RFC 6335 standards. More info: https://github.com/kubernetes/design-proposals-archive/blob/main/architecture/identifiers.md
  --spec.template.spec.containers.[N].ports.[N].protocol
    optional    string    body    Protocol for port. Must be UDP, TCP, or SCTP. Defaults to "TCP".
    
    Possible enum values:
     - `"SCTP"` is the SCTP protocol.
     - `"TCP"` is the TCP protocol.
     - `"UDP"` is the UDP protocol.
  --spec.template.spec.containers.[N].readinessProbe.exec.command.[N]
    optional    array<string>    body    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  --spec.template.spec.containers.[N].readinessProbe.failureThreshold
    optional    integer    body    Minimum consecutive failures for the probe to be considered failed after having succeeded. Defaults to 3. Minimum value is 1.
  --spec.template.spec.containers.[N].readinessProbe.httpGet.host
    optional    string    body    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  --spec.template.spec.containers.[N].readinessProbe.httpGet.httpHeaders.[N].name
    optional    string    body    The header field name
  --spec.template.spec.containers.[N].readinessProbe.httpGet.httpHeaders.[N].value
    optional    string    body    The header field value
  --spec.template.spec.containers.[N].readinessProbe.httpGet.path
    optional    string    body    Path to access on the HTTP server.
  --spec.template.spec.containers.[N].readinessProbe.httpGet.port
    optional    string    body    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  --spec.template.spec.containers.[N].readinessProbe.httpGet.scheme
    optional    string    body    Scheme to use for connecting to the host. Defaults to HTTP.
    
    Possible enum values:
     - `"HTTP"` means that the scheme used will be http://
     - `"HTTPS"` means that the scheme used will be https://
  --spec.template.spec.containers.[N].readinessProbe.initialDelaySeconds
    optional    integer    body    Number of seconds after the container has started before liveness probes are initiated. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  --spec.template.spec.containers.[N].readinessProbe.periodSeconds
    optional    integer    body    How often (in seconds) to perform the probe. Default to 10 seconds. Minimum value is 1.
  --spec.template.spec.containers.[N].readinessProbe.successThreshold
    optional    integer    body    Minimum consecutive successes for the probe to be considered successful after having failed. Defaults to 1. Must be 1 for liveness and startup. Minimum value is 1.
  --spec.template.spec.containers.[N].readinessProbe.tcpSocket.host
    optional    string    body    Optional: Host name to connect to, defaults to the pod IP.
  --spec.template.spec.containers.[N].readinessProbe.tcpSocket.port
    optional    string    body    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  --spec.template.spec.containers.[N].readinessProbe.timeoutSeconds
    optional    integer    body    Number of seconds after which the probe times out. Defaults to 1 second. Minimum value is 1. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  --spec.template.spec.containers.[N].resources.limits.{*}
    optional    string    body    Limits describes the maximum amount of compute resources allowed. More info: https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/
  --spec.template.spec.containers.[N].resources.requests.{*}
    optional    string    body    Requests describes the minimum amount of compute resources required. If Requests is omitted for a container, it defaults to Limits if that is explicitly specified, otherwise to an implementation-defined value. More info: https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/
  --spec.template.spec.containers.[N].restartPolicy
    optional    string    body    RestartPolicy defines the restart behavior of individual containers in a pod. This field may only be set for init containers, and the only allowed value is "Always". For non-init containers or when this field is not specified, the restart behavior is defined by the Pod's restart policy and the container type. Setting the RestartPolicy as "Always" for the init container will have the following effect: this init container will be continually restarted on exit until all regular containers have terminated. Once all regular containers have completed, all init containers with restartPolicy "Always" will be shut down. This lifecycle differs from normal init containers and is often referred to as a "sidecar" container. Although this init container still starts in the init container sequence, it does not wait for the container to complete before proceeding to the next init container. Instead, the next init container starts immediately after this init container is started, or after any startupProbe has successfully completed.
  --spec.template.spec.containers.[N].startupProbe.exec.command.[N]
    optional    array<string>    body    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  --spec.template.spec.containers.[N].startupProbe.failureThreshold
    optional    integer    body    Minimum consecutive failures for the probe to be considered failed after having succeeded. Defaults to 3. Minimum value is 1.
  --spec.template.spec.containers.[N].startupProbe.httpGet.host
    optional    string    body    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  --spec.template.spec.containers.[N].startupProbe.httpGet.httpHeaders.[N].name
    optional    string    body    The header field name
  --spec.template.spec.containers.[N].startupProbe.httpGet.httpHeaders.[N].value
    optional    string    body    The header field value
  --spec.template.spec.containers.[N].startupProbe.httpGet.path
    optional    string    body    Path to access on the HTTP server.
  --spec.template.spec.containers.[N].startupProbe.httpGet.port
    optional    string    body    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  --spec.template.spec.containers.[N].startupProbe.httpGet.scheme
    optional    string    body    Scheme to use for connecting to the host. Defaults to HTTP.
    
    Possible enum values:
     - `"HTTP"` means that the scheme used will be http://
     - `"HTTPS"` means that the scheme used will be https://
  --spec.template.spec.containers.[N].startupProbe.initialDelaySeconds
    optional    integer    body    Number of seconds after the container has started before liveness probes are initiated. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  --spec.template.spec.containers.[N].startupProbe.periodSeconds
    optional    integer    body    How often (in seconds) to perform the probe. Default to 10 seconds. Minimum value is 1.
  --spec.template.spec.containers.[N].startupProbe.successThreshold
    optional    integer    body    Minimum consecutive successes for the probe to be considered successful after having failed. Defaults to 1. Must be 1 for liveness and startup. Minimum value is 1.
  --spec.template.spec.containers.[N].startupProbe.tcpSocket.host
    optional    string    body    Optional: Host name to connect to, defaults to the pod IP.
  --spec.template.spec.containers.[N].startupProbe.tcpSocket.port
    optional    string    body    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  --spec.template.spec.containers.[N].startupProbe.timeoutSeconds
    optional    integer    body    Number of seconds after which the probe times out. Defaults to 1 second. Minimum value is 1. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  --spec.template.spec.containers.[N].stdin
    optional    boolean    body    Whether this container should allocate a buffer for stdin in the container runtime. If this is not set, reads from stdin in the container will always result in EOF. Default is false.
  --spec.template.spec.containers.[N].terminationMessagePath
    optional    string    body    Optional: Path at which the file to which the container's termination message will be written is mounted into the container's filesystem. Message written is intended to be brief final status, such as an assertion failure message. Will be truncated by the node if greater than 4096 bytes. The total message length across all containers will be limited to 12kb. Defaults to /dev/termination-log. Cannot be updated.
  --spec.template.spec.containers.[N].terminationMessagePolicy
    optional    string    body    Indicate how the termination message should be populated. File will use the contents of terminationMessagePath to populate the container status message on both success and failure. FallbackToLogsOnError will use the last chunk of container log output if the termination message file is empty and the container exited with an error. The log output is limited to 2048 bytes or 80 lines, whichever is smaller. Defaults to File. Cannot be updated.
    
    Possible enum values:
     - `"FallbackToLogsOnError"` will read the most recent contents of the container logs for the container status message when the container exits with an error and the terminationMessagePath has no contents.
     - `"File"` is the default behavior and will set the container status message to the contents of the container's terminationMessagePath when the container exits.
  --spec.template.spec.containers.[N].tty
    optional    boolean    body    Whether this container should allocate a TTY for itself, also requires 'stdin' to be true. Default is false.
  --spec.template.spec.containers.[N].volumeMounts.[N].extendPathMode
    optional    string    body    Extend the volume path by appending the pod metadata to the path according to specified  pattern. which provide a way of directory isolation and help prevent the writing conflict between different pods.
  --spec.template.spec.containers.[N].volumeMounts.[N].mountPath
    optional    string    body    Path within the container at which the volume should be mounted.
  --spec.template.spec.containers.[N].volumeMounts.[N].name
    optional    string    body    This must match the Name of a Volume.
  --spec.template.spec.containers.[N].volumeMounts.[N].readOnly
    optional    boolean    body    Mounted read-only if true, read-write otherwise (false or unspecified). Defaults to false.
  --spec.template.spec.containers.[N].volumeMounts.[N].subPath
    optional    string    body    Path within the volume from which the container's volume should be mounted. Defaults to "" (volume's root). Absolute paths cannot be used.
  --spec.template.spec.containers.[N].volumeMounts.[N].subPathExpr
    optional    string    body    Expanded path within the volume from which the container's volume should be mounted. Behaves similarly to SubPath but environment variable references $(VAR_NAME) are expanded using the container's environment. Defaults to "" (volume's root). SubPathExpr and SubPath are mutually exclusive.
  --spec.template.spec.containers.[N].workingDir
    optional    string    body    Container's working directory. If not specified, the container runtime's default will be used, which might be configured in the container image. Cannot be updated. Only absolute paths are supported
  --spec.template.spec.dnsConfig.nameservers.[N]
    optional    array<string>    body    A list of DNS name server IP addresses and the max length of the list is 3. This will be appended to the base nameservers generated from DNSPolicy. Duplicated nameservers will be removed and total number of nameservers cannot exceed three, if exceeds, the extra part will be discarded and an event alarm will be reported.
  --spec.template.spec.dnsConfig.options.[N].name
    optional    string    body    Name is this DNS resolver option's name. Required.
  --spec.template.spec.dnsConfig.options.[N].value
    optional    string    body    Value is this DNS resolver option's value.
  --spec.template.spec.dnsConfig.searches.[N]
    optional    array<string>    body    A list of DNS search domains for host-name lookup. The max length of the list is 3. Unless ExpandDNSConfig is enabled, the max length is 32. This will be appended to the base search paths generated from DNSPolicy. Duplicated search paths will be removed.
  --spec.template.spec.dnsPolicy
    optional    string    body    Set DNS policy for the pod. Valid values are 'Default' or 'None'. DNS parameters given in DNSConfig will be merged with the policy selected with DNSPolicy. Possible enum values:
     - `"Default"` indicates that the pod should use the default (as determined by kubelet) DNS settings.
     - `"None"` indicates that the pod should use empty DNS settings. DNS parameters such as nameservers and search paths should be defined via DNSConfig.
  --spec.template.spec.extraEphemeralStorage.sizeInGiB
    optional    integer    body    The size of the ephemeralStorage volume in gibibytes (GiB).
  --spec.template.spec.hostAliases.[N].hostnames.[N]
    optional    array<string>    body    Hostnames for the above IP address.
  --spec.template.spec.hostAliases.[N].ip
    optional    string    body    IP address of the host file entry.
  --spec.template.spec.hostname
    optional    string    body    Specifies the hostname of the Pod If not specified, the pod's hostname will be set to a system-defined value. Generally, the DNS_LABLE definition in RFC 1123 must be met. In burst scenarios, the DNS_SUBDOMAIN definition with a maximum length of 63 characters must be met. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  --spec.template.spec.imagePullSecrets.[N].name
    optional    string    body    Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  --spec.template.spec.initContainers.[N].args.[N]
    optional    array<string>    body    Arguments to the entrypoint. The container image's CMD is used if this is not provided. Variable references $(VAR_NAME) are expanded using the container's environment. If a variable cannot be resolved, the reference in the input string will be unchanged. Double $$ are reduced to a single $, which allows for escaping the $(VAR_NAME) syntax: i.e. "$$(VAR_NAME)" will produce the string literal "$(VAR_NAME)". Escaped references will never be expanded, regardless of whether the variable exists or not. Cannot be updated. More info: https://kubernetes.io/docs/tasks/inject-data-application/define-command-argument-container/#running-a-command-in-a-shell
  --spec.template.spec.initContainers.[N].command.[N]
    optional    array<string>    body    Entrypoint array. Not executed within a shell. The container image's ENTRYPOINT is used if this is not provided. Variable references $(VAR_NAME) are expanded using the container's environment. If a variable cannot be resolved, the reference in the input string will be unchanged. Double $$ are reduced to a single $, which allows for escaping the $(VAR_NAME) syntax: i.e. "$$(VAR_NAME)" will produce the string literal "$(VAR_NAME)". Escaped references will never be expanded, regardless of whether the variable exists or not. Cannot be updated. More info: https://kubernetes.io/docs/tasks/inject-data-application/define-command-argument-container/#running-a-command-in-a-shell
  --spec.template.spec.initContainers.[N].env.[N].name
    optional    string    body    Name of the environment variable. Must be a C_IDENTIFIER. If the name is duplicated, the later value will overwrite the earlier value. A valid environment variable name must consist of alphabetic characters, digits, '_', '-', or '.', and must not start with a digit
  --spec.template.spec.initContainers.[N].env.[N].value
    optional    string    body    Variable references $(VAR_NAME) are expanded using the previously defined environment variables in the container and any service environment variables. If a variable cannot be resolved, the reference in the input string will be unchanged. Double $$ are reduced to a single $, which allows for escaping the $(VAR_NAME) syntax: i.e. "$$(VAR_NAME)" will produce the string literal "$(VAR_NAME)". Escaped references will never be expanded, regardless of whether the variable exists or not. Defaults to "".
  --spec.template.spec.initContainers.[N].env.[N].valueFrom.configMapKeyRef.key
    optional    string    body    The key to select. A valid config key must consist of alphanumeric characters, '-', '_' or '.', and length cannot exceed 253
  --spec.template.spec.initContainers.[N].env.[N].valueFrom.configMapKeyRef.name
    optional    string    body    Name of the referent. Complies with the definition of DNS_SUBDOMAIN in RFC 1123. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  --spec.template.spec.initContainers.[N].env.[N].valueFrom.configMapKeyRef.optional
    optional    boolean    body    Specify whether the ConfigMap or its key must be defined
  --spec.template.spec.initContainers.[N].env.[N].valueFrom.fieldRef.apiVersion
    optional    string    body    Version of the schema the FieldPath is written in terms of, defaults to "v1". Only "v1" is supported currently
  --spec.template.spec.initContainers.[N].env.[N].valueFrom.fieldRef.fieldPath
    optional    string    body    Path of the field to select in the specified API version. Only annotations, labels, uid, name and namespace are supported.
  --spec.template.spec.initContainers.[N].env.[N].valueFrom.resourceFieldRef.containerName
    optional    string    body    Container name: required for volumes, optional for env vars
  --spec.template.spec.initContainers.[N].env.[N].valueFrom.resourceFieldRef.divisor
    optional    string    body    Specifies the output format of the exposed resources, defaults to "1". If divisor is set to zero or is not set, the configuration is displayed as zero, but actually still use the default "1". More info: https://kubernetes.io/docs/reference/kubernetes-api/common-definitions/quantity/#Quantity
  --spec.template.spec.initContainers.[N].env.[N].valueFrom.resourceFieldRef.resource
    optional    string    body    Required: resource to select, only resources limits and requests (limits.cpu, limits.memory, requests.cpu and requests.memory) are currently supported.
  --spec.template.spec.initContainers.[N].env.[N].valueFrom.secretKeyRef.key
    optional    string    body    The key of the secret to select from.  Must be a valid secret key which consist of alphanumeric characters, '-', '_' or '.', and length cannot exceed 253
  --spec.template.spec.initContainers.[N].env.[N].valueFrom.secretKeyRef.name
    optional    string    body    Name of the referent. Complies with the definition of DNS_SUBDOMAIN in RFC 1123. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  --spec.template.spec.initContainers.[N].env.[N].valueFrom.secretKeyRef.optional
    optional    boolean    body    Specify whether the Secret or its key must be defined
  --spec.template.spec.initContainers.[N].envFrom.[N].configMapRef.name
    optional    string    body    Name of the referent. Complies with the definition of DNS_SUBDOMAIN in RFC 1123. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  --spec.template.spec.initContainers.[N].envFrom.[N].configMapRef.optional
    optional    boolean    body    Specify whether the ConfigMap must be defined
  --spec.template.spec.initContainers.[N].envFrom.[N].prefix
    optional    string    body    An optional identifier to prepend to each key in the ConfigMap or Secret. Must be a C_IDENTIFIER. A valid environment variable name must consist of alphabetic characters, digits, '_', '-', or '.', and must not start with a digit
  --spec.template.spec.initContainers.[N].envFrom.[N].secretRef.name
    optional    string    body    Name of the referent. Complies with the definition of DNS_SUBDOMAIN in RFC 1123. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  --spec.template.spec.initContainers.[N].envFrom.[N].secretRef.optional
    optional    boolean    body    Specify whether the Secret must be defined
  --spec.template.spec.initContainers.[N].image
    optional    string    body    Container image name. More info: https://kubernetes.io/docs/concepts/containers/images This field is optional to allow higher level config management to default or override container images in workload controllers like Deployments and StatefulSets.
  --spec.template.spec.initContainers.[N].lifecycle.postStart.exec.command.[N]
    optional    array<string>    body    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  --spec.template.spec.initContainers.[N].lifecycle.postStart.httpGet.host
    optional    string    body    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  --spec.template.spec.initContainers.[N].lifecycle.postStart.httpGet.httpHeaders.[N].name
    optional    string    body    The header field name
  --spec.template.spec.initContainers.[N].lifecycle.postStart.httpGet.httpHeaders.[N].value
    optional    string    body    The header field value
  --spec.template.spec.initContainers.[N].lifecycle.postStart.httpGet.path
    optional    string    body    Path to access on the HTTP server.
  --spec.template.spec.initContainers.[N].lifecycle.postStart.httpGet.port
    optional    string    body    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  --spec.template.spec.initContainers.[N].lifecycle.postStart.httpGet.scheme
    optional    string    body    Scheme to use for connecting to the host. Defaults to HTTP.
    
    Possible enum values:
     - `"HTTP"` means that the scheme used will be http://
     - `"HTTPS"` means that the scheme used will be https://
  --spec.template.spec.initContainers.[N].lifecycle.preStop.exec.command.[N]
    optional    array<string>    body    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  --spec.template.spec.initContainers.[N].lifecycle.preStop.httpGet.host
    optional    string    body    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  --spec.template.spec.initContainers.[N].lifecycle.preStop.httpGet.httpHeaders.[N].name
    optional    string    body    The header field name
  --spec.template.spec.initContainers.[N].lifecycle.preStop.httpGet.httpHeaders.[N].value
    optional    string    body    The header field value
  --spec.template.spec.initContainers.[N].lifecycle.preStop.httpGet.path
    optional    string    body    Path to access on the HTTP server.
  --spec.template.spec.initContainers.[N].lifecycle.preStop.httpGet.port
    optional    string    body    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  --spec.template.spec.initContainers.[N].lifecycle.preStop.httpGet.scheme
    optional    string    body    Scheme to use for connecting to the host. Defaults to HTTP.
    
    Possible enum values:
     - `"HTTP"` means that the scheme used will be http://
     - `"HTTPS"` means that the scheme used will be https://
  --spec.template.spec.initContainers.[N].livenessProbe.exec.command.[N]
    optional    array<string>    body    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  --spec.template.spec.initContainers.[N].livenessProbe.failureThreshold
    optional    integer    body    Minimum consecutive failures for the probe to be considered failed after having succeeded. Defaults to 3. Minimum value is 1.
  --spec.template.spec.initContainers.[N].livenessProbe.httpGet.host
    optional    string    body    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  --spec.template.spec.initContainers.[N].livenessProbe.httpGet.httpHeaders.[N].name
    optional    string    body    The header field name
  --spec.template.spec.initContainers.[N].livenessProbe.httpGet.httpHeaders.[N].value
    optional    string    body    The header field value
  --spec.template.spec.initContainers.[N].livenessProbe.httpGet.path
    optional    string    body    Path to access on the HTTP server.
  --spec.template.spec.initContainers.[N].livenessProbe.httpGet.port
    optional    string    body    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  --spec.template.spec.initContainers.[N].livenessProbe.httpGet.scheme
    optional    string    body    Scheme to use for connecting to the host. Defaults to HTTP.
    
    Possible enum values:
     - `"HTTP"` means that the scheme used will be http://
     - `"HTTPS"` means that the scheme used will be https://
  --spec.template.spec.initContainers.[N].livenessProbe.initialDelaySeconds
    optional    integer    body    Number of seconds after the container has started before liveness probes are initiated. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  --spec.template.spec.initContainers.[N].livenessProbe.periodSeconds
    optional    integer    body    How often (in seconds) to perform the probe. Default to 10 seconds. Minimum value is 1.
  --spec.template.spec.initContainers.[N].livenessProbe.successThreshold
    optional    integer    body    Minimum consecutive successes for the probe to be considered successful after having failed. Defaults to 1. Must be 1 for liveness and startup. Minimum value is 1.
  --spec.template.spec.initContainers.[N].livenessProbe.tcpSocket.host
    optional    string    body    Optional: Host name to connect to, defaults to the pod IP.
  --spec.template.spec.initContainers.[N].livenessProbe.tcpSocket.port
    optional    string    body    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  --spec.template.spec.initContainers.[N].livenessProbe.timeoutSeconds
    optional    integer    body    Number of seconds after which the probe times out. Defaults to 1 second. Minimum value is 1. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  --spec.template.spec.initContainers.[N].name
    optional    string    body    Name of the container specified as a DNS_LABEL. Each container in a pod must have a unique name (DNS_LABEL). Cannot be updated.
  --spec.template.spec.initContainers.[N].ports.[N].containerPort
    optional    integer    body    Number of port to expose on the pod's IP address. This must be a valid port number, 0 < x < 65536.
  --spec.template.spec.initContainers.[N].ports.[N].name
    optional    string    body    If specified, this must be an IANA_SVC_NAME and unique within the pod. Each named port in a pod must have a unique name. Name for the port that can be referred to by services. Complies with RFC 6335 standards. More info: https://github.com/kubernetes/design-proposals-archive/blob/main/architecture/identifiers.md
  --spec.template.spec.initContainers.[N].ports.[N].protocol
    optional    string    body    Protocol for port. Must be UDP, TCP, or SCTP. Defaults to "TCP".
    
    Possible enum values:
     - `"SCTP"` is the SCTP protocol.
     - `"TCP"` is the TCP protocol.
     - `"UDP"` is the UDP protocol.
  --spec.template.spec.initContainers.[N].readinessProbe.exec.command.[N]
    optional    array<string>    body    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  --spec.template.spec.initContainers.[N].readinessProbe.failureThreshold
    optional    integer    body    Minimum consecutive failures for the probe to be considered failed after having succeeded. Defaults to 3. Minimum value is 1.
  --spec.template.spec.initContainers.[N].readinessProbe.httpGet.host
    optional    string    body    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  --spec.template.spec.initContainers.[N].readinessProbe.httpGet.httpHeaders.[N].name
    optional    string    body    The header field name
  --spec.template.spec.initContainers.[N].readinessProbe.httpGet.httpHeaders.[N].value
    optional    string    body    The header field value
  --spec.template.spec.initContainers.[N].readinessProbe.httpGet.path
    optional    string    body    Path to access on the HTTP server.
  --spec.template.spec.initContainers.[N].readinessProbe.httpGet.port
    optional    string    body    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  --spec.template.spec.initContainers.[N].readinessProbe.httpGet.scheme
    optional    string    body    Scheme to use for connecting to the host. Defaults to HTTP.
    
    Possible enum values:
     - `"HTTP"` means that the scheme used will be http://
     - `"HTTPS"` means that the scheme used will be https://
  --spec.template.spec.initContainers.[N].readinessProbe.initialDelaySeconds
    optional    integer    body    Number of seconds after the container has started before liveness probes are initiated. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  --spec.template.spec.initContainers.[N].readinessProbe.periodSeconds
    optional    integer    body    How often (in seconds) to perform the probe. Default to 10 seconds. Minimum value is 1.
  --spec.template.spec.initContainers.[N].readinessProbe.successThreshold
    optional    integer    body    Minimum consecutive successes for the probe to be considered successful after having failed. Defaults to 1. Must be 1 for liveness and startup. Minimum value is 1.
  --spec.template.spec.initContainers.[N].readinessProbe.tcpSocket.host
    optional    string    body    Optional: Host name to connect to, defaults to the pod IP.
  --spec.template.spec.initContainers.[N].readinessProbe.tcpSocket.port
    optional    string    body    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  --spec.template.spec.initContainers.[N].readinessProbe.timeoutSeconds
    optional    integer    body    Number of seconds after which the probe times out. Defaults to 1 second. Minimum value is 1. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  --spec.template.spec.initContainers.[N].resources.limits.{*}
    optional    string    body    Limits describes the maximum amount of compute resources allowed. More info: https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/
  --spec.template.spec.initContainers.[N].resources.requests.{*}
    optional    string    body    Requests describes the minimum amount of compute resources required. If Requests is omitted for a container, it defaults to Limits if that is explicitly specified, otherwise to an implementation-defined value. More info: https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/
  --spec.template.spec.initContainers.[N].restartPolicy
    optional    string    body    RestartPolicy defines the restart behavior of individual containers in a pod. This field may only be set for init containers, and the only allowed value is "Always". For non-init containers or when this field is not specified, the restart behavior is defined by the Pod's restart policy and the container type. Setting the RestartPolicy as "Always" for the init container will have the following effect: this init container will be continually restarted on exit until all regular containers have terminated. Once all regular containers have completed, all init containers with restartPolicy "Always" will be shut down. This lifecycle differs from normal init containers and is often referred to as a "sidecar" container. Although this init container still starts in the init container sequence, it does not wait for the container to complete before proceeding to the next init container. Instead, the next init container starts immediately after this init container is started, or after any startupProbe has successfully completed.
  --spec.template.spec.initContainers.[N].startupProbe.exec.command.[N]
    optional    array<string>    body    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  --spec.template.spec.initContainers.[N].startupProbe.failureThreshold
    optional    integer    body    Minimum consecutive failures for the probe to be considered failed after having succeeded. Defaults to 3. Minimum value is 1.
  --spec.template.spec.initContainers.[N].startupProbe.httpGet.host
    optional    string    body    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  --spec.template.spec.initContainers.[N].startupProbe.httpGet.httpHeaders.[N].name
    optional    string    body    The header field name
  --spec.template.spec.initContainers.[N].startupProbe.httpGet.httpHeaders.[N].value
    optional    string    body    The header field value
  --spec.template.spec.initContainers.[N].startupProbe.httpGet.path
    optional    string    body    Path to access on the HTTP server.
  --spec.template.spec.initContainers.[N].startupProbe.httpGet.port
    optional    string    body    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  --spec.template.spec.initContainers.[N].startupProbe.httpGet.scheme
    optional    string    body    Scheme to use for connecting to the host. Defaults to HTTP.
    
    Possible enum values:
     - `"HTTP"` means that the scheme used will be http://
     - `"HTTPS"` means that the scheme used will be https://
  --spec.template.spec.initContainers.[N].startupProbe.initialDelaySeconds
    optional    integer    body    Number of seconds after the container has started before liveness probes are initiated. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  --spec.template.spec.initContainers.[N].startupProbe.periodSeconds
    optional    integer    body    How often (in seconds) to perform the probe. Default to 10 seconds. Minimum value is 1.
  --spec.template.spec.initContainers.[N].startupProbe.successThreshold
    optional    integer    body    Minimum consecutive successes for the probe to be considered successful after having failed. Defaults to 1. Must be 1 for liveness and startup. Minimum value is 1.
  --spec.template.spec.initContainers.[N].startupProbe.tcpSocket.host
    optional    string    body    Optional: Host name to connect to, defaults to the pod IP.
  --spec.template.spec.initContainers.[N].startupProbe.tcpSocket.port
    optional    string    body    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  --spec.template.spec.initContainers.[N].startupProbe.timeoutSeconds
    optional    integer    body    Number of seconds after which the probe times out. Defaults to 1 second. Minimum value is 1. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  --spec.template.spec.initContainers.[N].stdin
    optional    boolean    body    Whether this container should allocate a buffer for stdin in the container runtime. If this is not set, reads from stdin in the container will always result in EOF. Default is false.
  --spec.template.spec.initContainers.[N].terminationMessagePath
    optional    string    body    Optional: Path at which the file to which the container's termination message will be written is mounted into the container's filesystem. Message written is intended to be brief final status, such as an assertion failure message. Will be truncated by the node if greater than 4096 bytes. The total message length across all containers will be limited to 12kb. Defaults to /dev/termination-log. Cannot be updated.
  --spec.template.spec.initContainers.[N].terminationMessagePolicy
    optional    string    body    Indicate how the termination message should be populated. File will use the contents of terminationMessagePath to populate the container status message on both success and failure. FallbackToLogsOnError will use the last chunk of container log output if the termination message file is empty and the container exited with an error. The log output is limited to 2048 bytes or 80 lines, whichever is smaller. Defaults to File. Cannot be updated.
    
    Possible enum values:
     - `"FallbackToLogsOnError"` will read the most recent contents of the container logs for the container status message when the container exits with an error and the terminationMessagePath has no contents.
     - `"File"` is the default behavior and will set the container status message to the contents of the container's terminationMessagePath when the container exits.
  --spec.template.spec.initContainers.[N].tty
    optional    boolean    body    Whether this container should allocate a TTY for itself, also requires 'stdin' to be true. Default is false.
  --spec.template.spec.initContainers.[N].volumeMounts.[N].extendPathMode
    optional    string    body    Extend the volume path by appending the pod metadata to the path according to specified  pattern. which provide a way of directory isolation and help prevent the writing conflict between different pods.
  --spec.template.spec.initContainers.[N].volumeMounts.[N].mountPath
    optional    string    body    Path within the container at which the volume should be mounted.
  --spec.template.spec.initContainers.[N].volumeMounts.[N].name
    optional    string    body    This must match the Name of a Volume.
  --spec.template.spec.initContainers.[N].volumeMounts.[N].readOnly
    optional    boolean    body    Mounted read-only if true, read-write otherwise (false or unspecified). Defaults to false.
  --spec.template.spec.initContainers.[N].volumeMounts.[N].subPath
    optional    string    body    Path within the volume from which the container's volume should be mounted. Defaults to "" (volume's root). Absolute paths cannot be used.
  --spec.template.spec.initContainers.[N].volumeMounts.[N].subPathExpr
    optional    string    body    Expanded path within the volume from which the container's volume should be mounted. Behaves similarly to SubPath but environment variable references $(VAR_NAME) are expanded using the container's environment. Defaults to "" (volume's root). SubPathExpr and SubPath are mutually exclusive.
  --spec.template.spec.initContainers.[N].workingDir
    optional    string    body    Container's working directory. If not specified, the container runtime's default will be used, which might be configured in the container image. Cannot be updated. Only absolute paths are supported
  --spec.template.spec.restartPolicy
    optional    string    body    Restart policy for all containers within the pod. One of Always, OnFailure, Never. Default to Always. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle/#restart-policy
    
    Possible enum values:
     - `"Always"`
     - `"Never"`
     - `"OnFailure"`
  --spec.template.spec.setHostnameAsFQDN
    optional    boolean    body    If true the pod's hostname will be configured as the pod's FQDN, rather than the leaf name (the default). In Linux containers, this means setting the FQDN in the hostname field of the kernel (the nodename field of struct utsname). In Windows containers, this means setting the registry value of hostname for the registry key HKEY_LOCAL_MACHINE\SYSTEM\CurrentControlSet\Services\Tcpip\Parameters to FQDN. If a pod does not have FQDN, this has no effect. Default to false.
  --spec.template.spec.shareProcessNamespace
    optional    boolean    body    Share a single process namespace between all of the containers in a pod. When this is set containers will be able to view and signal processes from other containers in the same pod, and the first process in each container will not be assigned PID 1. HostPID and ShareProcessNamespace cannot both be set. Optional: Default to false.
  --spec.template.spec.terminationGracePeriodSeconds
    optional    integer    body    Optional duration in seconds the pod needs to terminate gracefully. May be decreased in delete request. Value must be non-negative integer. The value zero indicates stop immediately via the kill signal (no opportunity to shut down). If this value is nil, the default grace period will be used instead. The grace period is the duration in seconds after the processes running in the pod are sent a termination signal and the time when the processes are forcibly halted with a kill signal. Set this value longer than the expected cleanup time for your process. Defaults to 30 seconds.
  --spec.template.spec.volumes.[N].configMap.defaultMode
    optional    integer    body    defaultMode is optional: mode bits used to set permissions on created files by default. Must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. Defaults to 0644. Directories within the path are not affected by this setting. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  --spec.template.spec.volumes.[N].configMap.items.[N].key
    optional    string    body    key is the key to project.
  --spec.template.spec.volumes.[N].configMap.items.[N].mode
    optional    integer    body    mode is Optional: mode bits used to set permissions on this file. Must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. If not specified, the volume defaultMode will be used. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  --spec.template.spec.volumes.[N].configMap.items.[N].path
    optional    string    body    path is the relative path of the file to map the key to. May not be an absolute path. May not contain the path element '..'. May not start with the string '..'.
  --spec.template.spec.volumes.[N].configMap.name
    optional    string    body    Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  --spec.template.spec.volumes.[N].configMap.optional
    optional    boolean    body    optional specify whether the ConfigMap or its keys must be defined
  --spec.template.spec.volumes.[N].downwardAPI.defaultMode
    optional    integer    body    Optional: mode bits to use on created files by default. Must be a Optional: mode bits used to set permissions on created files by default. Must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. Defaults to 0644. Directories within the path are not affected by this setting. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  --spec.template.spec.volumes.[N].downwardAPI.items.[N].fieldRef.apiVersion
    optional    string    body    Version of the schema the FieldPath is written in terms of, defaults to "v1". Only "v1" is supported currently
  --spec.template.spec.volumes.[N].downwardAPI.items.[N].fieldRef.fieldPath
    optional    string    body    Path of the field to select in the specified API version. Only annotations, labels, uid, name and namespace are supported.
  --spec.template.spec.volumes.[N].downwardAPI.items.[N].mode
    optional    integer    body    Optional: mode bits used to set permissions on this file, must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. If not specified, the volume defaultMode will be used. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  --spec.template.spec.volumes.[N].downwardAPI.items.[N].path
    optional    string    body    Required: Path is the relative path name of the file to be created. Must not be absolute or contain the '..' path. Must be utf-8 encoded. The first item of the relative path must not start with '..'
  --spec.template.spec.volumes.[N].downwardAPI.items.[N].resourceFieldRef.containerName
    optional    string    body    Container name: required for volumes, optional for env vars
  --spec.template.spec.volumes.[N].downwardAPI.items.[N].resourceFieldRef.divisor
    optional    string    body    Specifies the output format of the exposed resources, defaults to "1". If divisor is set to zero or is not set, the configuration is displayed as zero, but actually still use the default "1". More info: https://kubernetes.io/docs/reference/kubernetes-api/common-definitions/quantity/#Quantity
  --spec.template.spec.volumes.[N].downwardAPI.items.[N].resourceFieldRef.resource
    optional    string    body    Required: resource to select, only resources limits and requests (limits.cpu, limits.memory, requests.cpu and requests.memory) are currently supported.
  --spec.template.spec.volumes.[N].emptyDir.medium
    optional    string    body    medium represents what type of storage medium should back this directory. The default is "" which means to use the node's default medium. Must be an empty string (default) or Memory. More info: https://kubernetes.io/docs/concepts/storage/volumes#emptydir
  --spec.template.spec.volumes.[N].emptyDir.sizeLimit
    optional    string    body    sizeLimit is the total amount of local storage required for this EmptyDir volume. The size limit is also applicable for memory medium. The maximum usage on memory medium EmptyDir would be the minimum value between the SizeLimit specified here and the sum of memory limits of all containers in a pod. The default is nil which means that the limit is undefined. It takes effect only when medium is memory. More info: https://kubernetes.io/docs/concepts/storage/volumes/#emptydir
  --spec.template.spec.volumes.[N].name
    optional    string    body    name of the volume. Must be a DNS_LABEL and unique within the pod. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  --spec.template.spec.volumes.[N].persistentVolumeClaim.claimName
    optional    string    body    claimName is the name of a PersistentVolumeClaim in the same namespace as the pod using this volume. More info: https://kubernetes.io/docs/concepts/storage/persistent-volumes#persistentvolumeclaims
  --spec.template.spec.volumes.[N].persistentVolumeClaim.readOnly
    optional    boolean    body    readOnly Will force the ReadOnly setting in VolumeMounts. Default false.
  --spec.template.spec.volumes.[N].projected.defaultMode
    optional    integer    body    defaultMode are the mode bits used to set permissions on created files by default. Must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. Directories within the path are not affected by this setting. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  --spec.template.spec.volumes.[N].projected.sources.[N].configMap.items.[N].key
    optional    string    body    key is the key to project.
  --spec.template.spec.volumes.[N].projected.sources.[N].configMap.items.[N].mode
    optional    integer    body    mode is Optional: mode bits used to set permissions on this file. Must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. If not specified, the volume defaultMode will be used. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  --spec.template.spec.volumes.[N].projected.sources.[N].configMap.items.[N].path
    optional    string    body    path is the relative path of the file to map the key to. May not be an absolute path. May not contain the path element '..'. May not start with the string '..'.
  --spec.template.spec.volumes.[N].projected.sources.[N].configMap.name
    optional    string    body    Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  --spec.template.spec.volumes.[N].projected.sources.[N].configMap.optional
    optional    boolean    body    optional specify whether the ConfigMap or its keys must be defined
  --spec.template.spec.volumes.[N].projected.sources.[N].downwardAPI.items.[N].fieldRef.apiVersion
    optional    string    body    Version of the schema the FieldPath is written in terms of, defaults to "v1". Only "v1" is supported currently
  --spec.template.spec.volumes.[N].projected.sources.[N].downwardAPI.items.[N].fieldRef.fieldPath
    optional    string    body    Path of the field to select in the specified API version. Only annotations, labels, uid, name and namespace are supported.
  --spec.template.spec.volumes.[N].projected.sources.[N].downwardAPI.items.[N].mode
    optional    integer    body    Optional: mode bits used to set permissions on this file, must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. If not specified, the volume defaultMode will be used. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  --spec.template.spec.volumes.[N].projected.sources.[N].downwardAPI.items.[N].path
    optional    string    body    Required: Path is the relative path name of the file to be created. Must not be absolute or contain the '..' path. Must be utf-8 encoded. The first item of the relative path must not start with '..'
  --spec.template.spec.volumes.[N].projected.sources.[N].downwardAPI.items.[N].resourceFieldRef.containerName
    optional    string    body    Container name: required for volumes, optional for env vars
  --spec.template.spec.volumes.[N].projected.sources.[N].downwardAPI.items.[N].resourceFieldRef.divisor
    optional    string    body    Specifies the output format of the exposed resources, defaults to "1". If divisor is set to zero or is not set, the configuration is displayed as zero, but actually still use the default "1". More info: https://kubernetes.io/docs/reference/kubernetes-api/common-definitions/quantity/#Quantity
  --spec.template.spec.volumes.[N].projected.sources.[N].downwardAPI.items.[N].resourceFieldRef.resource
    optional    string    body    Required: resource to select, only resources limits and requests (limits.cpu, limits.memory, requests.cpu and requests.memory) are currently supported.
  --spec.template.spec.volumes.[N].projected.sources.[N].secret.items.[N].key
    optional    string    body    key is the key to project.
  --spec.template.spec.volumes.[N].projected.sources.[N].secret.items.[N].mode
    optional    integer    body    mode is Optional: mode bits used to set permissions on this file. Must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. If not specified, the volume defaultMode will be used. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  --spec.template.spec.volumes.[N].projected.sources.[N].secret.items.[N].path
    optional    string    body    path is the relative path of the file to map the key to. May not be an absolute path. May not contain the path element '..'. May not start with the string '..'.
  --spec.template.spec.volumes.[N].projected.sources.[N].secret.name
    optional    string    body    Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  --spec.template.spec.volumes.[N].projected.sources.[N].secret.optional
    optional    boolean    body    optional field specify whether the Secret or its key must be defined
  --spec.template.spec.volumes.[N].secret.defaultMode
    optional    integer    body    defaultMode is Optional: mode bits used to set permissions on created files by default. Must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. Defaults to 0644. Directories within the path are not affected by this setting. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  --spec.template.spec.volumes.[N].secret.items.[N].key
    optional    string    body    key is the key to project.
  --spec.template.spec.volumes.[N].secret.items.[N].mode
    optional    integer    body    mode is Optional: mode bits used to set permissions on this file. Must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. If not specified, the volume defaultMode will be used. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  --spec.template.spec.volumes.[N].secret.items.[N].path
    optional    string    body    path is the relative path of the file to map the key to. May not be an absolute path. May not contain the path element '..'. May not start with the string '..'.
  --spec.template.spec.volumes.[N].secret.optional
    optional    boolean    body    optional field specify whether the Secret or its keys must be defined
  --spec.template.spec.volumes.[N].secret.secretName
    optional    string    body    secretName is the name of the secret in the pod's namespace to use. More info: https://kubernetes.io/docs/concepts/storage/volumes#secret
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCI createNamespacedDeployment/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCI createNamespacedDeployment/v2 --skeleton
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
      "generateName": "string",
      "labels": {
        "{*}": "value"
      },
      "name": "string",
      "namespace": "string"
    },
    "spec": {
      "replicas": 0,
      "selector": {
        "matchExpressions": [
          {
            "key": "string",
            "operator": "string",
            "values": [
              {}
            ]
          }
        ],
        "matchLabels": {
          "{*}": "value"
        }
      },
      "strategy": {
        "rollingUpdate": {
          "maxSurge": "string",
          "maxUnavailable": "string"
        },
        "type": "Recreate"
      },
      "template": {
        "metadata": {
          "annotations": {
            "{*}": "value"
          },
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
          "activeDeadlineSeconds": 0,
          "affinity": {
            "nodeAffinity": {
              "requiredDuringSchedulingIgnoredDuringExecution": {
                "nodeSelectorTerms": [
                  {
                    "matchExpressions": [
                      {
                        "key": "string",
                        "operator": "DoesNotExist",
                        "values": [
                          {}
                        ]
                      }
                    ]
                  }
                ]
              }
            },
            "podAntiAffinity": {
              "preferredDuringSchedulingIgnoredDuringExecution": [
                {
                  "podAffinityTerm": {
                    "labelSelector": {
                      "matchExpressions": [
                        {
                          "key": "string",
                          "operator": "string",
                          "values": [
                            {}
                          ]
                        }
                      ],
                      "matchLabels": {
                        "{*}": "value"
                      }
                    },
                    "namespaces": [
                      {}
                    ],
                    "topologyKey": "string"
                  },
                  "weight": 0
                }
              ],
              "requiredDuringSchedulingIgnoredDuringExecution": [
                {
                  "labelSelector": {
                    "matchExpressions": [
                      {
                        "key": "string",
                        "operator": "string",
                        "values": [
                          {}
                        ]
                      }
                    ],
                    "matchLabels": {
                      "{*}": "value"
                    }
                  },
                  "namespaces": [
                    {}
                  ],
                  "topologyKey": "string"
                }
              ]
            }
          },
          "containers": [
            {
              "args": [
                {}
              ],
              "command": [
                {}
              ],
              "env": [
                {
                  "name": "string",
                  "value": "string",
                  "valueFrom": {
                    "configMapKeyRef": {
                      "key": "string",
                      "name": "string",
                      "optional": true
                    },
                    "fieldRef": {
                      "apiVersion": "string",
                      "fieldPath": "string"
                    },
                    "resourceFieldRef": {
                      "containerName": "string",
                      "divisor": "string",
                      "resource": "string"
                    },
                    "secretKeyRef": {
                      "key": "string",
                      "name": "string",
                      "optional": true
                    }
                  }
                }
              ],
              "envFrom": [
                {
                  "configMapRef": {
                    "name": "string",
                    "optional": true
                  },
                  "prefix": "string",
                  "secretRef": {
                    "name": "string",
                    "optional": true
                  }
                }
              ],
              "image": "string",
              "lifecycle": {
                "postStart": {
                  "exec": {
                    "command": [
                      {}
                    ]
                  },
                  "httpGet": {
                    "host": "string",
                    "httpHeaders": [
                      {
                        "name": "string",
                        "value": "string"
                      }
                    ],
                    "path": "string",
                    "port": "string",
                    "scheme": "HTTP"
                  }
                },
                "preStop": {
                  "exec": {
                    "command": [
                      {}
                    ]
                  },
                  "httpGet": {
                    "host": "string",
                    "httpHeaders": [
                      {
                        "name": "string",
                        "value": "string"
                      }
                    ],
                    "path": "string",
                    "port": "string",
                    "scheme": "HTTP"
                  }
                }
              },
              "livenessProbe": {
                "exec": {
                  "command": [
                    {}
                  ]
                },
                "failureThreshold": 0,
                "httpGet": {
                  "host": "string",
                  "httpHeaders": [
                    {
                      "name": "string",
                      "value": "string"
                    }
                  ],
                  "path": "string",
                  "port": "string",
                  "scheme": "HTTP"
                },
                "initialDelaySeconds": 0,
                "periodSeconds": 0,
                "successThreshold": 0,
                "tcpSocket": {
                  "host": "string",
                  "port": "string"
                },
                "timeoutSeconds": 0
              },
              "name": "string",
              "ports": [
                {
                  "containerPort": 0,
                  "name": "string",
                  "protocol": "SCTP"
                }
              ],
              "readinessProbe": {
                "exec": {
                  "command": [
                    {}
                  ]
                },
                "failureThreshold": 0,
                "httpGet": {
                  "host": "string",
                  "httpHeaders": [
                    {
                      "name": "string",
                      "value": "string"
                    }
                  ],
                  "path": "string",
                  "port": "string",
                  "scheme": "HTTP"
                },
                "initialDelaySeconds": 0,
                "periodSeconds": 0,
                "successThreshold": 0,
                "tcpSocket": {
                  "host": "string",
                  "port": "string"
                },
                "timeoutSeconds": 0
              },
              "resources": {
                "limits": {
                  "{*}": "value"
                },
                "requests": {
                  "{*}": "value"
                }
              },
              "restartPolicy": "string",
              "startupProbe": {
                "exec": {
                  "command": [
                    {}
                  ]
                },
                "failureThreshold": 0,
                "httpGet": {
                  "host": "string",
                  "httpHeaders": [
                    {
                      "name": "string",
                      "value": "string"
                    }
                  ],
                  "path": "string",
                  "port": "string",
                  "scheme": "HTTP"
                },
                "initialDelaySeconds": 0,
                "periodSeconds": 0,
                "successThreshold": 0,
                "tcpSocket": {
                  "host": "string",
                  "port": "string"
                },
                "timeoutSeconds": 0
              },
              "stdin": true,
              "terminationMessagePath": "string",
              "terminationMessagePolicy": "FallbackToLogsOnError",
              "tty": true,
              "volumeMounts": [
                {
                  "extendPathMode": "string",
                  "mountPath": "string",
                  "name": "string",
                  "readOnly": true,
                  "subPath": "string",
                  "subPathExpr": "string"
                }
              ],
              "workingDir": "string"
            }
          ],
          "dnsConfig": {
            "nameservers": [
              {}
            ],
            "options": [
              {
                "name": "string",
                "value": "string"
              }
            ],
            "searches": [
              {}
            ]
          },
          "dnsPolicy": "Default",
          "extraEphemeralStorage": {
            "sizeInGiB": 0
          },
          "hostAliases": [
            {
              "hostnames": [
                {}
              ],
              "ip": "string"
            }
          ],
          "hostname": "string",
          "imagePullSecrets": [
            {
              "name": "string"
            }
          ],
          "initContainers": [
            {
              "args": [
                {}
              ],
              "command": [
                {}
              ],
              "env": [
                {
                  "name": "string",
                  "value": "string",
                  "valueFrom": {
                    "configMapKeyRef": {
                      "key": "string",
                      "name": "string",
                      "optional": true
                    },
                    "fieldRef": {
                      "apiVersion": "string",
                      "fieldPath": "string"
                    },
                    "resourceFieldRef": {
                      "containerName": "string",
                      "divisor": "string",
                      "resource": "string"
                    },
                    "secretKeyRef": {
                      "key": "string",
                      "name": "string",
                      "optional": true
                    }
                  }
                }
              ],
              "envFrom": [
                {
                  "configMapRef": {
                    "name": "string",
                    "optional": true
                  },
                  "prefix": "string",
                  "secretRef": {
                    "name": "string",
                    "optional": true
                  }
                }
              ],
              "image": "string",
              "lifecycle": {
                "postStart": {
                  "exec": {
                    "command": [
                      {}
                    ]
                  },
                  "httpGet": {
                    "host": "string",
                    "httpHeaders": [
                      {
                        "name": "string",
                        "value": "string"
                      }
                    ],
                    "path": "string",
                    "port": "string",
                    "scheme": "HTTP"
                  }
                },
                "preStop": {
                  "exec": {
                    "command": [
                      {}
                    ]
                  },
                  "httpGet": {
                    "host": "string",
                    "httpHeaders": [
                      {
                        "name": "string",
                        "value": "string"
                      }
                    ],
                    "path": "string",
                    "port": "string",
                    "scheme": "HTTP"
                  }
                }
              },
              "livenessProbe": {
                "exec": {
                  "command": [
                    {}
                  ]
                },
                "failureThreshold": 0,
                "httpGet": {
                  "host": "string",
                  "httpHeaders": [
                    {
                      "name": "string",
                      "value": "string"
                    }
                  ],
                  "path": "string",
                  "port": "string",
                  "scheme": "HTTP"
                },
                "initialDelaySeconds": 0,
                "periodSeconds": 0,
                "successThreshold": 0,
                "tcpSocket": {
                  "host": "string",
                  "port": "string"
                },
                "timeoutSeconds": 0
              },
              "name": "string",
              "ports": [
                {
                  "containerPort": 0,
                  "name": "string",
                  "protocol": "SCTP"
                }
              ],
              "readinessProbe": {
                "exec": {
                  "command": [
                    {}
                  ]
                },
                "failureThreshold": 0,
                "httpGet": {
                  "host": "string",
                  "httpHeaders": [
                    {
                      "name": "string",
                      "value": "string"
                    }
                  ],
                  "path": "string",
                  "port": "string",
                  "scheme": "HTTP"
                },
                "initialDelaySeconds": 0,
                "periodSeconds": 0,
                "successThreshold": 0,
                "tcpSocket": {
                  "host": "string",
                  "port": "string"
                },
                "timeoutSeconds": 0
              },
              "resources": {
                "limits": {
                  "{*}": "value"
                },
                "requests": {
                  "{*}": "value"
                }
              },
              "restartPolicy": "string",
              "startupProbe": {
                "exec": {
                  "command": [
                    {}
                  ]
                },
                "failureThreshold": 0,
                "httpGet": {
                  "host": "string",
                  "httpHeaders": [
                    {
                      "name": "string",
                      "value": "string"
                    }
                  ],
                  "path": "string",
                  "port": "string",
                  "scheme": "HTTP"
                },
                "initialDelaySeconds": 0,
                "periodSeconds": 0,
                "successThreshold": 0,
                "tcpSocket": {
                  "host": "string",
                  "port": "string"
                },
                "timeoutSeconds": 0
              },
              "stdin": true,
              "terminationMessagePath": "string",
              "terminationMessagePolicy": "FallbackToLogsOnError",
              "tty": true,
              "volumeMounts": [
                {
                  "extendPathMode": "string",
                  "mountPath": "string",
                  "name": "string",
                  "readOnly": true,
                  "subPath": "string",
                  "subPathExpr": "string"
                }
              ],
              "workingDir": "string"
            }
          ],
          "restartPolicy": "Always",
          "setHostnameAsFQDN": true,
          "shareProcessNamespace": true,
          "terminationGracePeriodSeconds": 0,
          "volumes": [
            {
              "configMap": {
                "defaultMode": 0,
                "items": [
                  {
                    "key": "string",
                    "mode": 0,
                    "path": "string"
                  }
                ],
                "name": "string",
                "optional": true
              },
              "downwardAPI": {
                "defaultMode": 0,
                "items": [
                  {
                    "fieldRef": {
                      "apiVersion": "string",
                      "fieldPath": "string"
                    },
                    "mode": 0,
                    "path": "string",
                    "resourceFieldRef": {
                      "containerName": "string",
                      "divisor": "string",
                      "resource": "string"
                    }
                  }
                ]
              },
              "emptyDir": {
                "medium": "string",
                "sizeLimit": "string"
              },
              "name": "string",
              "persistentVolumeClaim": {
                "claimName": "string",
                "readOnly": true
              },
              "projected": {
                "defaultMode": 0,
                "sources": [
                  {
                    "configMap": {
                      "items": [
                        {
                          "key": "string",
                          "mode": 0,
                          "path": "string"
                        }
                      ],
                      "name": "string",
                      "optional": true
                    },
                    "downwardAPI": {
                      "items": [
                        {
                          "fieldRef": {
                            "apiVersion": "string",
                            "fieldPath": "string"
                          },
                          "mode": 0,
                          "path": "string",
                          "resourceFieldRef": {
                            "containerName": "string",
                            "divisor": "string",
                            "resource": "string"
                          }
                        }
                      ]
                    },
                    "secret": {
                      "items": [
                        {
                          "key": "string",
                          "mode": 0,
                          "path": "string"
                        }
                      ],
                      "name": "string",
                      "optional": true
                    }
                  }
                ]
              },
              "secret": {
                "defaultMode": 0,
                "items": [
                  {
                    "key": "string",
                    "mode": 0,
                    "path": "string"
                  }
                ],
                "optional": true,
                "secretName": "string"
              }
            }
          ]
        }
      }
    }
  },
  "path": {
    "namespace": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CCI createNamespacedDeployment/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
  metadata.creationTimestamp
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  metadata.deletionGracePeriodSeconds
    integer    Number of seconds allowed for this object to gracefully terminate before it will be removed from the system. Only set when deletionTimestamp is also set. May only be shortened. Read-only.
  metadata.deletionTimestamp
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  metadata.finalizers.[N]
    array<string>    Must be empty before the object is deleted from the registry. Each entry is an identifier for the responsible component that will remove the entry from the list. If the deletionTimestamp of the object is non-nil, entries in this list can only be removed. Finalizers may be processed and removed in any order.  Order is NOT enforced because it introduces significant risk of stuck finalizers. finalizers is a shared field, any actor with permission can reorder it. If the finalizer list is processed in order, then this can lead to a situation in which the component responsible for the first finalizer in the list is waiting for a signal (field value, external system, or other) produced by a component responsible for a finalizer later in the list, resulting in a deadlock. Without enforced ordering finalizers are free to order amongst themselves and are not vulnerable to ordering changes in the list.
  metadata.generateName
    string    GenerateName is an optional prefix, used by the server, to generate a unique name ONLY IF the Name field has not been provided. If this field is used, the name returned to the client will be different than the name passed. This value will also be combined with a unique suffix. The provided value has the same validation rules as the Name field, and may be truncated by the length of the suffix required to make the value unique on the server.
    
    If this field is specified and the generated name exists, the server will return a 409.
    
    Applied only if Name is not specified. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#idempotency
  metadata.generation
    integer    A sequence number representing a specific generation of the desired state. Populated by the system. Read-only.
  metadata.labels.{*}
    string    Map of string keys and values that can be used to organize and categorize (scope and select) objects. May match selectors of replication controllers and services. More info: http://kubernetes.io/docs/user-guide/labels
  metadata.name
    string    Name must be unique within a namespace. Is required when creating resources, although some resources may allow a client to request the generation of an appropriate name automatically. Name is primarily intended for creation idempotence and configuration definition. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/identifiers#names
  metadata.namespace
    string    Namespace defines the space within which each name must be unique. An empty namespace is equivalent to the "default" namespace, but "default" is the canonical representation. Not all objects are required to be scoped to a namespace - the value of this field for those objects will be empty.
    
    Must be a DNS_LABEL. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/namespaces
  metadata.ownerReferences.[N].apiVersion
    string    API version of the referent.
  metadata.ownerReferences.[N].blockOwnerDeletion
    boolean    If true, AND if the owner has the "foregroundDeletion" finalizer, then the owner cannot be deleted from the key-value store until this reference is removed. See https://kubernetes.io/docs/concepts/architecture/garbage-collection/#foreground-deletion for how the garbage collector interacts with this field and enforces the foreground deletion. Defaults to false. To set this field, a user needs "delete" permission of the owner, otherwise 422 (Unprocessable Entity) will be returned.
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
    string    Deprecated: selfLink is a legacy read-only field that is no longer populated by the system.
  metadata.uid
    string    UID is the unique in time and space value for this object. It is typically generated by the server on successful creation of a resource and is not allowed to change on PUT operations.
    
    Populated by the system. Read-only. More info: http://kubernetes.io/docs/user-guide/identifiers#uids
  spec.replicas
    integer    Number of desired pods. This is a pointer to distinguish between explicit zero and not specified. Defaults to 1.
  spec.selector.matchExpressions.[N].key
    string    key is the label key that the selector applies to.
  spec.selector.matchExpressions.[N].operator
    string    operator represents a key's relationship to a set of values. Valid operators are In, NotIn, Exists and DoesNotExist.
  spec.selector.matchExpressions.[N].values.[N]
    array<string>    values is an array of string values. If the operator is In or NotIn, the values array must be non-empty. If the operator is Exists or DoesNotExist, the values array must be empty. This array is replaced during a strategic merge patch.
  spec.selector.matchLabels.{*}
    string    matchLabels is a map of {key,value} pairs. A single {key,value} in the matchLabels map is equivalent to an element of matchExpressions, whose key field is "key", the operator is "In", and the values array contains only "value". The requirements are ANDed.
  spec.strategy.rollingUpdate.maxSurge
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  spec.strategy.rollingUpdate.maxUnavailable
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  spec.strategy.type
    string    Type of deployment. Can be "Recreate" or "RollingUpdate". Default is RollingUpdate.
    
    Possible enum values:
     - `"Recreate"` Kill all existing pods before creating new ones.
     - `"RollingUpdate"` Replace the old ReplicaSets by new one using rolling update i.e gradually scale down the old ReplicaSets and scale up the new one.
  spec.template.metadata.annotations.{*}
    string    Annotations is an unstructured key value map stored with a resource that may be set by external tools to store and retrieve arbitrary metadata. They are not queryable and should be preserved when modifying objects. More info: http://kubernetes.io/docs/user-guide/annotations
  spec.template.metadata.creationTimestamp
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  spec.template.metadata.deletionGracePeriodSeconds
    integer    Number of seconds allowed for this object to gracefully terminate before it will be removed from the system. Only set when deletionTimestamp is also set. May only be shortened. Read-only.
  spec.template.metadata.deletionTimestamp
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  spec.template.metadata.finalizers.[N]
    array<string>    Must be empty before the object is deleted from the registry. Each entry is an identifier for the responsible component that will remove the entry from the list. If the deletionTimestamp of the object is non-nil, entries in this list can only be removed. Finalizers may be processed and removed in any order.  Order is NOT enforced because it introduces significant risk of stuck finalizers. finalizers is a shared field, any actor with permission can reorder it. If the finalizer list is processed in order, then this can lead to a situation in which the component responsible for the first finalizer in the list is waiting for a signal (field value, external system, or other) produced by a component responsible for a finalizer later in the list, resulting in a deadlock. Without enforced ordering finalizers are free to order amongst themselves and are not vulnerable to ordering changes in the list.
  spec.template.metadata.generateName
    string    GenerateName is an optional prefix, used by the server, to generate a unique name ONLY IF the Name field has not been provided. If this field is used, the name returned to the client will be different than the name passed. This value will also be combined with a unique suffix. The provided value has the same validation rules as the Name field, and may be truncated by the length of the suffix required to make the value unique on the server.
    
    If this field is specified and the generated name exists, the server will return a 409.
    
    Applied only if Name is not specified. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#idempotency
  spec.template.metadata.generation
    integer    A sequence number representing a specific generation of the desired state. Populated by the system. Read-only.
  spec.template.metadata.labels.{*}
    string    Map of string keys and values that can be used to organize and categorize (scope and select) objects. May match selectors of replication controllers and services. More info: http://kubernetes.io/docs/user-guide/labels
  spec.template.metadata.name
    string    Name must be unique within a namespace. Is required when creating resources, although some resources may allow a client to request the generation of an appropriate name automatically. Name is primarily intended for creation idempotence and configuration definition. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/identifiers#names
  spec.template.metadata.namespace
    string    Namespace defines the space within which each name must be unique. An empty namespace is equivalent to the "default" namespace, but "default" is the canonical representation. Not all objects are required to be scoped to a namespace - the value of this field for those objects will be empty.
    
    Must be a DNS_LABEL. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/namespaces
  spec.template.metadata.ownerReferences.[N].apiVersion
    string    API version of the referent.
  spec.template.metadata.ownerReferences.[N].blockOwnerDeletion
    boolean    If true, AND if the owner has the "foregroundDeletion" finalizer, then the owner cannot be deleted from the key-value store until this reference is removed. See https://kubernetes.io/docs/concepts/architecture/garbage-collection/#foreground-deletion for how the garbage collector interacts with this field and enforces the foreground deletion. Defaults to false. To set this field, a user needs "delete" permission of the owner, otherwise 422 (Unprocessable Entity) will be returned.
  spec.template.metadata.ownerReferences.[N].controller
    boolean    If true, this reference points to the managing controller.
  spec.template.metadata.ownerReferences.[N].kind
    string    Kind of the referent. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  spec.template.metadata.ownerReferences.[N].name
    string    Name of the referent. More info: http://kubernetes.io/docs/user-guide/identifiers#names
  spec.template.metadata.ownerReferences.[N].uid
    string    UID of the referent. More info: http://kubernetes.io/docs/user-guide/identifiers#uids
  spec.template.metadata.resourceVersion
    string    An opaque value that represents the internal version of this object that can be used by clients to determine when objects have changed. May be used for optimistic concurrency, change detection, and the watch operation on a resource or set of resources. Clients must treat these values as opaque and passed unmodified back to the server. They may only be valid for a particular resource or set of resources.
    
    Populated by the system. Read-only. Value must be treated as opaque by clients and . More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#concurrency-control-and-consistency
  spec.template.metadata.selfLink
    string    Deprecated: selfLink is a legacy read-only field that is no longer populated by the system.
  spec.template.metadata.uid
    string    UID is the unique in time and space value for this object. It is typically generated by the server on successful creation of a resource and is not allowed to change on PUT operations.
    
    Populated by the system. Read-only. More info: http://kubernetes.io/docs/user-guide/identifiers#uids
  spec.template.spec.activeDeadlineSeconds
    integer    Optional duration in seconds the pod may be active on the node relative to StartTime before the system will actively try to mark it failed and kill associated containers. Value must be a positive integer. This field is not applicable for Pods managed by a Deployment.
  spec.template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.[N].matchExpressions.[N].key
    string    The label key that the selector applies to. Only 'topology.kubernetes.io/zone', 'topology.kubernetes.io/region', 'failure-domain.beta.kubernetes.io/zone' and 'failure-domain.beta.kubernetes.io/region' are supported. If other keys are used, the affinity will be left empty
  spec.template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.[N].matchExpressions.[N].operator
    string    Represents a key's relationship to a set of values. Valid operators are In, NotIn, Exists, DoesNotExist. Gt, and Lt.
    
    Possible enum values:
     - `"DoesNotExist"`
     - `"Exists"`
     - `"Gt"`
     - `"In"`
     - `"Lt"`
     - `"NotIn"`
  spec.template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.[N].matchExpressions.[N].values.[N]
    array<string>    An array of string values. If the operator is In or NotIn, the values array must be non-empty. If the operator is Exists or DoesNotExist, the values array must be empty. If the operator is Gt or Lt, the values array must have a single element, which will be interpreted as an integer. This array is replaced during a strategic merge patch.
  spec.template.spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchExpressions.[N].key
    string    key is the label key that the selector applies to.
  spec.template.spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchExpressions.[N].operator
    string    operator represents a key's relationship to a set of values. Valid operators are In, NotIn, Exists and DoesNotExist.
  spec.template.spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchExpressions.[N].values.[N]
    array<string>    values is an array of string values. If the operator is In or NotIn, the values array must be non-empty. If the operator is Exists or DoesNotExist, the values array must be empty. This array is replaced during a strategic merge patch.
  spec.template.spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchLabels.{*}
    string    matchLabels is a map of {key,value} pairs. A single {key,value} in the matchLabels map is equivalent to an element of matchExpressions, whose key field is "key", the operator is "In", and the values array contains only "value". The requirements are ANDed.
  spec.template.spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.namespaces.[N]
    array<string>    namespaces specifies a static list of namespace names that the term applies to. The term is applied to the union of the namespaces listed in this field and the ones selected by namespaceSelector. null or empty namespaces list and null namespaceSelector means "this pod's namespace".
  spec.template.spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.topologyKey
    string    This pod should be co-located (affinity) or not co-located (anti-affinity) with the pods matching the labelSelector in the specified namespaces, where co-located is defined as running on a node whose value of the label with key topologyKey matches that of any node on which any of the selected pods is running. Empty topologyKey is not allowed.
  spec.template.spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].weight
    integer    weight associated with matching the corresponding podAffinityTerm, in the range 1-100.
  spec.template.spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchExpressions.[N].key
    string    key is the label key that the selector applies to.
  spec.template.spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchExpressions.[N].operator
    string    operator represents a key's relationship to a set of values. Valid operators are In, NotIn, Exists and DoesNotExist.
  spec.template.spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchExpressions.[N].values.[N]
    array<string>    values is an array of string values. If the operator is In or NotIn, the values array must be non-empty. If the operator is Exists or DoesNotExist, the values array must be empty. This array is replaced during a strategic merge patch.
  spec.template.spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchLabels.{*}
    string    matchLabels is a map of {key,value} pairs. A single {key,value} in the matchLabels map is equivalent to an element of matchExpressions, whose key field is "key", the operator is "In", and the values array contains only "value". The requirements are ANDed.
  spec.template.spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].namespaces.[N]
    array<string>    namespaces specifies a static list of namespace names that the term applies to. The term is applied to the union of the namespaces listed in this field and the ones selected by namespaceSelector. null or empty namespaces list and null namespaceSelector means "this pod's namespace".
  spec.template.spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].topologyKey
    string    This pod should be co-located (affinity) or not co-located (anti-affinity) with the pods matching the labelSelector in the specified namespaces, where co-located is defined as running on a node whose value of the label with key topologyKey matches that of any node on which any of the selected pods is running. Empty topologyKey is not allowed.
  spec.template.spec.containers.[N].args.[N]
    array<string>    Arguments to the entrypoint. The container image's CMD is used if this is not provided. Variable references $(VAR_NAME) are expanded using the container's environment. If a variable cannot be resolved, the reference in the input string will be unchanged. Double $$ are reduced to a single $, which allows for escaping the $(VAR_NAME) syntax: i.e. "$$(VAR_NAME)" will produce the string literal "$(VAR_NAME)". Escaped references will never be expanded, regardless of whether the variable exists or not. Cannot be updated. More info: https://kubernetes.io/docs/tasks/inject-data-application/define-command-argument-container/#running-a-command-in-a-shell
  spec.template.spec.containers.[N].command.[N]
    array<string>    Entrypoint array. Not executed within a shell. The container image's ENTRYPOINT is used if this is not provided. Variable references $(VAR_NAME) are expanded using the container's environment. If a variable cannot be resolved, the reference in the input string will be unchanged. Double $$ are reduced to a single $, which allows for escaping the $(VAR_NAME) syntax: i.e. "$$(VAR_NAME)" will produce the string literal "$(VAR_NAME)". Escaped references will never be expanded, regardless of whether the variable exists or not. Cannot be updated. More info: https://kubernetes.io/docs/tasks/inject-data-application/define-command-argument-container/#running-a-command-in-a-shell
  spec.template.spec.containers.[N].env.[N].name
    string    Name of the environment variable. Must be a C_IDENTIFIER. If the name is duplicated, the later value will overwrite the earlier value. A valid environment variable name must consist of alphabetic characters, digits, '_', '-', or '.', and must not start with a digit
  spec.template.spec.containers.[N].env.[N].value
    string    Variable references $(VAR_NAME) are expanded using the previously defined environment variables in the container and any service environment variables. If a variable cannot be resolved, the reference in the input string will be unchanged. Double $$ are reduced to a single $, which allows for escaping the $(VAR_NAME) syntax: i.e. "$$(VAR_NAME)" will produce the string literal "$(VAR_NAME)". Escaped references will never be expanded, regardless of whether the variable exists or not. Defaults to "".
  spec.template.spec.containers.[N].env.[N].valueFrom.configMapKeyRef.key
    string    The key to select. A valid config key must consist of alphanumeric characters, '-', '_' or '.', and length cannot exceed 253
  spec.template.spec.containers.[N].env.[N].valueFrom.configMapKeyRef.name
    string    Name of the referent. Complies with the definition of DNS_SUBDOMAIN in RFC 1123. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  spec.template.spec.containers.[N].env.[N].valueFrom.configMapKeyRef.optional
    boolean    Specify whether the ConfigMap or its key must be defined
  spec.template.spec.containers.[N].env.[N].valueFrom.fieldRef.apiVersion
    string    Version of the schema the FieldPath is written in terms of, defaults to "v1". Only "v1" is supported currently
  spec.template.spec.containers.[N].env.[N].valueFrom.fieldRef.fieldPath
    string    Path of the field to select in the specified API version. Only annotations, labels, uid, name and namespace are supported.
  spec.template.spec.containers.[N].env.[N].valueFrom.resourceFieldRef.containerName
    string    Container name: required for volumes, optional for env vars
  spec.template.spec.containers.[N].env.[N].valueFrom.resourceFieldRef.divisor
    string    Specifies the output format of the exposed resources, defaults to "1". If divisor is set to zero or is not set, the configuration is displayed as zero, but actually still use the default "1". More info: https://kubernetes.io/docs/reference/kubernetes-api/common-definitions/quantity/#Quantity
  spec.template.spec.containers.[N].env.[N].valueFrom.resourceFieldRef.resource
    string    Required: resource to select, only resources limits and requests (limits.cpu, limits.memory, requests.cpu and requests.memory) are currently supported.
  spec.template.spec.containers.[N].env.[N].valueFrom.secretKeyRef.key
    string    The key of the secret to select from.  Must be a valid secret key which consist of alphanumeric characters, '-', '_' or '.', and length cannot exceed 253
  spec.template.spec.containers.[N].env.[N].valueFrom.secretKeyRef.name
    string    Name of the referent. Complies with the definition of DNS_SUBDOMAIN in RFC 1123. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  spec.template.spec.containers.[N].env.[N].valueFrom.secretKeyRef.optional
    boolean    Specify whether the Secret or its key must be defined
  spec.template.spec.containers.[N].envFrom.[N].configMapRef.name
    string    Name of the referent. Complies with the definition of DNS_SUBDOMAIN in RFC 1123. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  spec.template.spec.containers.[N].envFrom.[N].configMapRef.optional
    boolean    Specify whether the ConfigMap must be defined
  spec.template.spec.containers.[N].envFrom.[N].prefix
    string    An optional identifier to prepend to each key in the ConfigMap or Secret. Must be a C_IDENTIFIER. A valid environment variable name must consist of alphabetic characters, digits, '_', '-', or '.', and must not start with a digit
  spec.template.spec.containers.[N].envFrom.[N].secretRef.name
    string    Name of the referent. Complies with the definition of DNS_SUBDOMAIN in RFC 1123. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  spec.template.spec.containers.[N].envFrom.[N].secretRef.optional
    boolean    Specify whether the Secret must be defined
  spec.template.spec.containers.[N].image
    string    Container image name. More info: https://kubernetes.io/docs/concepts/containers/images This field is optional to allow higher level config management to default or override container images in workload controllers like Deployments and StatefulSets.
  spec.template.spec.containers.[N].lifecycle.postStart.exec.command.[N]
    array<string>    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  spec.template.spec.containers.[N].lifecycle.postStart.httpGet.host
    string    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  spec.template.spec.containers.[N].lifecycle.postStart.httpGet.httpHeaders.[N].name
    string    The header field name
  spec.template.spec.containers.[N].lifecycle.postStart.httpGet.httpHeaders.[N].value
    string    The header field value
  spec.template.spec.containers.[N].lifecycle.postStart.httpGet.path
    string    Path to access on the HTTP server.
  spec.template.spec.containers.[N].lifecycle.postStart.httpGet.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  spec.template.spec.containers.[N].lifecycle.postStart.httpGet.scheme
    string    Scheme to use for connecting to the host. Defaults to HTTP.
    
    Possible enum values:
     - `"HTTP"` means that the scheme used will be http://
     - `"HTTPS"` means that the scheme used will be https://
  spec.template.spec.containers.[N].lifecycle.preStop.exec.command.[N]
    array<string>    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  spec.template.spec.containers.[N].lifecycle.preStop.httpGet.host
    string    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  spec.template.spec.containers.[N].lifecycle.preStop.httpGet.httpHeaders.[N].name
    string    The header field name
  spec.template.spec.containers.[N].lifecycle.preStop.httpGet.httpHeaders.[N].value
    string    The header field value
  spec.template.spec.containers.[N].lifecycle.preStop.httpGet.path
    string    Path to access on the HTTP server.
  spec.template.spec.containers.[N].lifecycle.preStop.httpGet.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  spec.template.spec.containers.[N].lifecycle.preStop.httpGet.scheme
    string    Scheme to use for connecting to the host. Defaults to HTTP.
    
    Possible enum values:
     - `"HTTP"` means that the scheme used will be http://
     - `"HTTPS"` means that the scheme used will be https://
  spec.template.spec.containers.[N].livenessProbe.exec.command.[N]
    array<string>    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  spec.template.spec.containers.[N].livenessProbe.failureThreshold
    integer    Minimum consecutive failures for the probe to be considered failed after having succeeded. Defaults to 3. Minimum value is 1.
  spec.template.spec.containers.[N].livenessProbe.httpGet.host
    string    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  spec.template.spec.containers.[N].livenessProbe.httpGet.httpHeaders.[N].name
    string    The header field name
  spec.template.spec.containers.[N].livenessProbe.httpGet.httpHeaders.[N].value
    string    The header field value
  spec.template.spec.containers.[N].livenessProbe.httpGet.path
    string    Path to access on the HTTP server.
  spec.template.spec.containers.[N].livenessProbe.httpGet.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  spec.template.spec.containers.[N].livenessProbe.httpGet.scheme
    string    Scheme to use for connecting to the host. Defaults to HTTP.
    
    Possible enum values:
     - `"HTTP"` means that the scheme used will be http://
     - `"HTTPS"` means that the scheme used will be https://
  spec.template.spec.containers.[N].livenessProbe.initialDelaySeconds
    integer    Number of seconds after the container has started before liveness probes are initiated. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  spec.template.spec.containers.[N].livenessProbe.periodSeconds
    integer    How often (in seconds) to perform the probe. Default to 10 seconds. Minimum value is 1.
  spec.template.spec.containers.[N].livenessProbe.successThreshold
    integer    Minimum consecutive successes for the probe to be considered successful after having failed. Defaults to 1. Must be 1 for liveness and startup. Minimum value is 1.
  spec.template.spec.containers.[N].livenessProbe.tcpSocket.host
    string    Optional: Host name to connect to, defaults to the pod IP.
  spec.template.spec.containers.[N].livenessProbe.tcpSocket.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  spec.template.spec.containers.[N].livenessProbe.timeoutSeconds
    integer    Number of seconds after which the probe times out. Defaults to 1 second. Minimum value is 1. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  spec.template.spec.containers.[N].name
    string    Name of the container specified as a DNS_LABEL. Each container in a pod must have a unique name (DNS_LABEL). Cannot be updated.
  spec.template.spec.containers.[N].ports.[N].containerPort
    integer    Number of port to expose on the pod's IP address. This must be a valid port number, 0 < x < 65536.
  spec.template.spec.containers.[N].ports.[N].name
    string    If specified, this must be an IANA_SVC_NAME and unique within the pod. Each named port in a pod must have a unique name. Name for the port that can be referred to by services. Complies with RFC 6335 standards. More info: https://github.com/kubernetes/design-proposals-archive/blob/main/architecture/identifiers.md
  spec.template.spec.containers.[N].ports.[N].protocol
    string    Protocol for port. Must be UDP, TCP, or SCTP. Defaults to "TCP".
    
    Possible enum values:
     - `"SCTP"` is the SCTP protocol.
     - `"TCP"` is the TCP protocol.
     - `"UDP"` is the UDP protocol.
  spec.template.spec.containers.[N].readinessProbe.exec.command.[N]
    array<string>    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  spec.template.spec.containers.[N].readinessProbe.failureThreshold
    integer    Minimum consecutive failures for the probe to be considered failed after having succeeded. Defaults to 3. Minimum value is 1.
  spec.template.spec.containers.[N].readinessProbe.httpGet.host
    string    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  spec.template.spec.containers.[N].readinessProbe.httpGet.httpHeaders.[N].name
    string    The header field name
  spec.template.spec.containers.[N].readinessProbe.httpGet.httpHeaders.[N].value
    string    The header field value
  spec.template.spec.containers.[N].readinessProbe.httpGet.path
    string    Path to access on the HTTP server.
  spec.template.spec.containers.[N].readinessProbe.httpGet.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  spec.template.spec.containers.[N].readinessProbe.httpGet.scheme
    string    Scheme to use for connecting to the host. Defaults to HTTP.
    
    Possible enum values:
     - `"HTTP"` means that the scheme used will be http://
     - `"HTTPS"` means that the scheme used will be https://
  spec.template.spec.containers.[N].readinessProbe.initialDelaySeconds
    integer    Number of seconds after the container has started before liveness probes are initiated. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  spec.template.spec.containers.[N].readinessProbe.periodSeconds
    integer    How often (in seconds) to perform the probe. Default to 10 seconds. Minimum value is 1.
  spec.template.spec.containers.[N].readinessProbe.successThreshold
    integer    Minimum consecutive successes for the probe to be considered successful after having failed. Defaults to 1. Must be 1 for liveness and startup. Minimum value is 1.
  spec.template.spec.containers.[N].readinessProbe.tcpSocket.host
    string    Optional: Host name to connect to, defaults to the pod IP.
  spec.template.spec.containers.[N].readinessProbe.tcpSocket.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  spec.template.spec.containers.[N].readinessProbe.timeoutSeconds
    integer    Number of seconds after which the probe times out. Defaults to 1 second. Minimum value is 1. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  spec.template.spec.containers.[N].resources.limits.{*}
    string    Limits describes the maximum amount of compute resources allowed. More info: https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/
  spec.template.spec.containers.[N].resources.requests.{*}
    string    Requests describes the minimum amount of compute resources required. If Requests is omitted for a container, it defaults to Limits if that is explicitly specified, otherwise to an implementation-defined value. More info: https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/
  spec.template.spec.containers.[N].restartPolicy
    string    RestartPolicy defines the restart behavior of individual containers in a pod. This field may only be set for init containers, and the only allowed value is "Always". For non-init containers or when this field is not specified, the restart behavior is defined by the Pod's restart policy and the container type. Setting the RestartPolicy as "Always" for the init container will have the following effect: this init container will be continually restarted on exit until all regular containers have terminated. Once all regular containers have completed, all init containers with restartPolicy "Always" will be shut down. This lifecycle differs from normal init containers and is often referred to as a "sidecar" container. Although this init container still starts in the init container sequence, it does not wait for the container to complete before proceeding to the next init container. Instead, the next init container starts immediately after this init container is started, or after any startupProbe has successfully completed.
  spec.template.spec.containers.[N].startupProbe.exec.command.[N]
    array<string>    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  spec.template.spec.containers.[N].startupProbe.failureThreshold
    integer    Minimum consecutive failures for the probe to be considered failed after having succeeded. Defaults to 3. Minimum value is 1.
  spec.template.spec.containers.[N].startupProbe.httpGet.host
    string    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  spec.template.spec.containers.[N].startupProbe.httpGet.httpHeaders.[N].name
    string    The header field name
  spec.template.spec.containers.[N].startupProbe.httpGet.httpHeaders.[N].value
    string    The header field value
  spec.template.spec.containers.[N].startupProbe.httpGet.path
    string    Path to access on the HTTP server.
  spec.template.spec.containers.[N].startupProbe.httpGet.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  spec.template.spec.containers.[N].startupProbe.httpGet.scheme
    string    Scheme to use for connecting to the host. Defaults to HTTP.
    
    Possible enum values:
     - `"HTTP"` means that the scheme used will be http://
     - `"HTTPS"` means that the scheme used will be https://
  spec.template.spec.containers.[N].startupProbe.initialDelaySeconds
    integer    Number of seconds after the container has started before liveness probes are initiated. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  spec.template.spec.containers.[N].startupProbe.periodSeconds
    integer    How often (in seconds) to perform the probe. Default to 10 seconds. Minimum value is 1.
  spec.template.spec.containers.[N].startupProbe.successThreshold
    integer    Minimum consecutive successes for the probe to be considered successful after having failed. Defaults to 1. Must be 1 for liveness and startup. Minimum value is 1.
  spec.template.spec.containers.[N].startupProbe.tcpSocket.host
    string    Optional: Host name to connect to, defaults to the pod IP.
  spec.template.spec.containers.[N].startupProbe.tcpSocket.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  spec.template.spec.containers.[N].startupProbe.timeoutSeconds
    integer    Number of seconds after which the probe times out. Defaults to 1 second. Minimum value is 1. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  spec.template.spec.containers.[N].stdin
    boolean    Whether this container should allocate a buffer for stdin in the container runtime. If this is not set, reads from stdin in the container will always result in EOF. Default is false.
  spec.template.spec.containers.[N].terminationMessagePath
    string    Optional: Path at which the file to which the container's termination message will be written is mounted into the container's filesystem. Message written is intended to be brief final status, such as an assertion failure message. Will be truncated by the node if greater than 4096 bytes. The total message length across all containers will be limited to 12kb. Defaults to /dev/termination-log. Cannot be updated.
  spec.template.spec.containers.[N].terminationMessagePolicy
    string    Indicate how the termination message should be populated. File will use the contents of terminationMessagePath to populate the container status message on both success and failure. FallbackToLogsOnError will use the last chunk of container log output if the termination message file is empty and the container exited with an error. The log output is limited to 2048 bytes or 80 lines, whichever is smaller. Defaults to File. Cannot be updated.
    
    Possible enum values:
     - `"FallbackToLogsOnError"` will read the most recent contents of the container logs for the container status message when the container exits with an error and the terminationMessagePath has no contents.
     - `"File"` is the default behavior and will set the container status message to the contents of the container's terminationMessagePath when the container exits.
  spec.template.spec.containers.[N].tty
    boolean    Whether this container should allocate a TTY for itself, also requires 'stdin' to be true. Default is false.
  spec.template.spec.containers.[N].volumeMounts.[N].extendPathMode
    string    Extend the volume path by appending the pod metadata to the path according to specified  pattern. which provide a way of directory isolation and help prevent the writing conflict between different pods.
  spec.template.spec.containers.[N].volumeMounts.[N].mountPath
    string    Path within the container at which the volume should be mounted.
  spec.template.spec.containers.[N].volumeMounts.[N].name
    string    This must match the Name of a Volume.
  spec.template.spec.containers.[N].volumeMounts.[N].readOnly
    boolean    Mounted read-only if true, read-write otherwise (false or unspecified). Defaults to false.
  spec.template.spec.containers.[N].volumeMounts.[N].subPath
    string    Path within the volume from which the container's volume should be mounted. Defaults to "" (volume's root). Absolute paths cannot be used.
  spec.template.spec.containers.[N].volumeMounts.[N].subPathExpr
    string    Expanded path within the volume from which the container's volume should be mounted. Behaves similarly to SubPath but environment variable references $(VAR_NAME) are expanded using the container's environment. Defaults to "" (volume's root). SubPathExpr and SubPath are mutually exclusive.
  spec.template.spec.containers.[N].workingDir
    string    Container's working directory. If not specified, the container runtime's default will be used, which might be configured in the container image. Cannot be updated. Only absolute paths are supported
  spec.template.spec.dnsConfig.nameservers.[N]
    array<string>    A list of DNS name server IP addresses and the max length of the list is 3. This will be appended to the base nameservers generated from DNSPolicy. Duplicated nameservers will be removed and total number of nameservers cannot exceed three, if exceeds, the extra part will be discarded and an event alarm will be reported.
  spec.template.spec.dnsConfig.options.[N].name
    string    Name is this DNS resolver option's name. Required.
  spec.template.spec.dnsConfig.options.[N].value
    string    Value is this DNS resolver option's value.
  spec.template.spec.dnsConfig.searches.[N]
    array<string>    A list of DNS search domains for host-name lookup. The max length of the list is 3. Unless ExpandDNSConfig is enabled, the max length is 32. This will be appended to the base search paths generated from DNSPolicy. Duplicated search paths will be removed.
  spec.template.spec.dnsPolicy
    string    Set DNS policy for the pod. Valid values are 'Default' or 'None'. DNS parameters given in DNSConfig will be merged with the policy selected with DNSPolicy. Possible enum values:
     - `"Default"` indicates that the pod should use the default (as determined by kubelet) DNS settings.
     - `"None"` indicates that the pod should use empty DNS settings. DNS parameters such as nameservers and search paths should be defined via DNSConfig.
  spec.template.spec.extraEphemeralStorage.sizeInGiB
    integer    The size of the ephemeralStorage volume in gibibytes (GiB).
  spec.template.spec.hostAliases.[N].hostnames.[N]
    array<string>    Hostnames for the above IP address.
  spec.template.spec.hostAliases.[N].ip
    string    IP address of the host file entry.
  spec.template.spec.hostname
    string    Specifies the hostname of the Pod If not specified, the pod's hostname will be set to a system-defined value. Generally, the DNS_LABLE definition in RFC 1123 must be met. In burst scenarios, the DNS_SUBDOMAIN definition with a maximum length of 63 characters must be met. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  spec.template.spec.imagePullSecrets.[N].name
    string    Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  spec.template.spec.initContainers.[N].args.[N]
    array<string>    Arguments to the entrypoint. The container image's CMD is used if this is not provided. Variable references $(VAR_NAME) are expanded using the container's environment. If a variable cannot be resolved, the reference in the input string will be unchanged. Double $$ are reduced to a single $, which allows for escaping the $(VAR_NAME) syntax: i.e. "$$(VAR_NAME)" will produce the string literal "$(VAR_NAME)". Escaped references will never be expanded, regardless of whether the variable exists or not. Cannot be updated. More info: https://kubernetes.io/docs/tasks/inject-data-application/define-command-argument-container/#running-a-command-in-a-shell
  spec.template.spec.initContainers.[N].command.[N]
    array<string>    Entrypoint array. Not executed within a shell. The container image's ENTRYPOINT is used if this is not provided. Variable references $(VAR_NAME) are expanded using the container's environment. If a variable cannot be resolved, the reference in the input string will be unchanged. Double $$ are reduced to a single $, which allows for escaping the $(VAR_NAME) syntax: i.e. "$$(VAR_NAME)" will produce the string literal "$(VAR_NAME)". Escaped references will never be expanded, regardless of whether the variable exists or not. Cannot be updated. More info: https://kubernetes.io/docs/tasks/inject-data-application/define-command-argument-container/#running-a-command-in-a-shell
  spec.template.spec.initContainers.[N].env.[N].name
    string    Name of the environment variable. Must be a C_IDENTIFIER. If the name is duplicated, the later value will overwrite the earlier value. A valid environment variable name must consist of alphabetic characters, digits, '_', '-', or '.', and must not start with a digit
  spec.template.spec.initContainers.[N].env.[N].value
    string    Variable references $(VAR_NAME) are expanded using the previously defined environment variables in the container and any service environment variables. If a variable cannot be resolved, the reference in the input string will be unchanged. Double $$ are reduced to a single $, which allows for escaping the $(VAR_NAME) syntax: i.e. "$$(VAR_NAME)" will produce the string literal "$(VAR_NAME)". Escaped references will never be expanded, regardless of whether the variable exists or not. Defaults to "".
  spec.template.spec.initContainers.[N].env.[N].valueFrom.configMapKeyRef.key
    string    The key to select. A valid config key must consist of alphanumeric characters, '-', '_' or '.', and length cannot exceed 253
  spec.template.spec.initContainers.[N].env.[N].valueFrom.configMapKeyRef.name
    string    Name of the referent. Complies with the definition of DNS_SUBDOMAIN in RFC 1123. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  spec.template.spec.initContainers.[N].env.[N].valueFrom.configMapKeyRef.optional
    boolean    Specify whether the ConfigMap or its key must be defined
  spec.template.spec.initContainers.[N].env.[N].valueFrom.fieldRef.apiVersion
    string    Version of the schema the FieldPath is written in terms of, defaults to "v1". Only "v1" is supported currently
  spec.template.spec.initContainers.[N].env.[N].valueFrom.fieldRef.fieldPath
    string    Path of the field to select in the specified API version. Only annotations, labels, uid, name and namespace are supported.
  spec.template.spec.initContainers.[N].env.[N].valueFrom.resourceFieldRef.containerName
    string    Container name: required for volumes, optional for env vars
  spec.template.spec.initContainers.[N].env.[N].valueFrom.resourceFieldRef.divisor
    string    Specifies the output format of the exposed resources, defaults to "1". If divisor is set to zero or is not set, the configuration is displayed as zero, but actually still use the default "1". More info: https://kubernetes.io/docs/reference/kubernetes-api/common-definitions/quantity/#Quantity
  spec.template.spec.initContainers.[N].env.[N].valueFrom.resourceFieldRef.resource
    string    Required: resource to select, only resources limits and requests (limits.cpu, limits.memory, requests.cpu and requests.memory) are currently supported.
  spec.template.spec.initContainers.[N].env.[N].valueFrom.secretKeyRef.key
    string    The key of the secret to select from.  Must be a valid secret key which consist of alphanumeric characters, '-', '_' or '.', and length cannot exceed 253
  spec.template.spec.initContainers.[N].env.[N].valueFrom.secretKeyRef.name
    string    Name of the referent. Complies with the definition of DNS_SUBDOMAIN in RFC 1123. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  spec.template.spec.initContainers.[N].env.[N].valueFrom.secretKeyRef.optional
    boolean    Specify whether the Secret or its key must be defined
  spec.template.spec.initContainers.[N].envFrom.[N].configMapRef.name
    string    Name of the referent. Complies with the definition of DNS_SUBDOMAIN in RFC 1123. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  spec.template.spec.initContainers.[N].envFrom.[N].configMapRef.optional
    boolean    Specify whether the ConfigMap must be defined
  spec.template.spec.initContainers.[N].envFrom.[N].prefix
    string    An optional identifier to prepend to each key in the ConfigMap or Secret. Must be a C_IDENTIFIER. A valid environment variable name must consist of alphabetic characters, digits, '_', '-', or '.', and must not start with a digit
  spec.template.spec.initContainers.[N].envFrom.[N].secretRef.name
    string    Name of the referent. Complies with the definition of DNS_SUBDOMAIN in RFC 1123. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  spec.template.spec.initContainers.[N].envFrom.[N].secretRef.optional
    boolean    Specify whether the Secret must be defined
  spec.template.spec.initContainers.[N].image
    string    Container image name. More info: https://kubernetes.io/docs/concepts/containers/images This field is optional to allow higher level config management to default or override container images in workload controllers like Deployments and StatefulSets.
  spec.template.spec.initContainers.[N].lifecycle.postStart.exec.command.[N]
    array<string>    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  spec.template.spec.initContainers.[N].lifecycle.postStart.httpGet.host
    string    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  spec.template.spec.initContainers.[N].lifecycle.postStart.httpGet.httpHeaders.[N].name
    string    The header field name
  spec.template.spec.initContainers.[N].lifecycle.postStart.httpGet.httpHeaders.[N].value
    string    The header field value
  spec.template.spec.initContainers.[N].lifecycle.postStart.httpGet.path
    string    Path to access on the HTTP server.
  spec.template.spec.initContainers.[N].lifecycle.postStart.httpGet.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  spec.template.spec.initContainers.[N].lifecycle.postStart.httpGet.scheme
    string    Scheme to use for connecting to the host. Defaults to HTTP.
    
    Possible enum values:
     - `"HTTP"` means that the scheme used will be http://
     - `"HTTPS"` means that the scheme used will be https://
  spec.template.spec.initContainers.[N].lifecycle.preStop.exec.command.[N]
    array<string>    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  spec.template.spec.initContainers.[N].lifecycle.preStop.httpGet.host
    string    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  spec.template.spec.initContainers.[N].lifecycle.preStop.httpGet.httpHeaders.[N].name
    string    The header field name
  spec.template.spec.initContainers.[N].lifecycle.preStop.httpGet.httpHeaders.[N].value
    string    The header field value
  spec.template.spec.initContainers.[N].lifecycle.preStop.httpGet.path
    string    Path to access on the HTTP server.
  spec.template.spec.initContainers.[N].lifecycle.preStop.httpGet.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  spec.template.spec.initContainers.[N].lifecycle.preStop.httpGet.scheme
    string    Scheme to use for connecting to the host. Defaults to HTTP.
    
    Possible enum values:
     - `"HTTP"` means that the scheme used will be http://
     - `"HTTPS"` means that the scheme used will be https://
  spec.template.spec.initContainers.[N].livenessProbe.exec.command.[N]
    array<string>    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  spec.template.spec.initContainers.[N].livenessProbe.failureThreshold
    integer    Minimum consecutive failures for the probe to be considered failed after having succeeded. Defaults to 3. Minimum value is 1.
  spec.template.spec.initContainers.[N].livenessProbe.httpGet.host
    string    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  spec.template.spec.initContainers.[N].livenessProbe.httpGet.httpHeaders.[N].name
    string    The header field name
  spec.template.spec.initContainers.[N].livenessProbe.httpGet.httpHeaders.[N].value
    string    The header field value
  spec.template.spec.initContainers.[N].livenessProbe.httpGet.path
    string    Path to access on the HTTP server.
  spec.template.spec.initContainers.[N].livenessProbe.httpGet.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  spec.template.spec.initContainers.[N].livenessProbe.httpGet.scheme
    string    Scheme to use for connecting to the host. Defaults to HTTP.
    
    Possible enum values:
     - `"HTTP"` means that the scheme used will be http://
     - `"HTTPS"` means that the scheme used will be https://
  spec.template.spec.initContainers.[N].livenessProbe.initialDelaySeconds
    integer    Number of seconds after the container has started before liveness probes are initiated. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  spec.template.spec.initContainers.[N].livenessProbe.periodSeconds
    integer    How often (in seconds) to perform the probe. Default to 10 seconds. Minimum value is 1.
  spec.template.spec.initContainers.[N].livenessProbe.successThreshold
    integer    Minimum consecutive successes for the probe to be considered successful after having failed. Defaults to 1. Must be 1 for liveness and startup. Minimum value is 1.
  spec.template.spec.initContainers.[N].livenessProbe.tcpSocket.host
    string    Optional: Host name to connect to, defaults to the pod IP.
  spec.template.spec.initContainers.[N].livenessProbe.tcpSocket.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  spec.template.spec.initContainers.[N].livenessProbe.timeoutSeconds
    integer    Number of seconds after which the probe times out. Defaults to 1 second. Minimum value is 1. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  spec.template.spec.initContainers.[N].name
    string    Name of the container specified as a DNS_LABEL. Each container in a pod must have a unique name (DNS_LABEL). Cannot be updated.
  spec.template.spec.initContainers.[N].ports.[N].containerPort
    integer    Number of port to expose on the pod's IP address. This must be a valid port number, 0 < x < 65536.
  spec.template.spec.initContainers.[N].ports.[N].name
    string    If specified, this must be an IANA_SVC_NAME and unique within the pod. Each named port in a pod must have a unique name. Name for the port that can be referred to by services. Complies with RFC 6335 standards. More info: https://github.com/kubernetes/design-proposals-archive/blob/main/architecture/identifiers.md
  spec.template.spec.initContainers.[N].ports.[N].protocol
    string    Protocol for port. Must be UDP, TCP, or SCTP. Defaults to "TCP".
    
    Possible enum values:
     - `"SCTP"` is the SCTP protocol.
     - `"TCP"` is the TCP protocol.
     - `"UDP"` is the UDP protocol.
  spec.template.spec.initContainers.[N].readinessProbe.exec.command.[N]
    array<string>    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  spec.template.spec.initContainers.[N].readinessProbe.failureThreshold
    integer    Minimum consecutive failures for the probe to be considered failed after having succeeded. Defaults to 3. Minimum value is 1.
  spec.template.spec.initContainers.[N].readinessProbe.httpGet.host
    string    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  spec.template.spec.initContainers.[N].readinessProbe.httpGet.httpHeaders.[N].name
    string    The header field name
  spec.template.spec.initContainers.[N].readinessProbe.httpGet.httpHeaders.[N].value
    string    The header field value
  spec.template.spec.initContainers.[N].readinessProbe.httpGet.path
    string    Path to access on the HTTP server.
  spec.template.spec.initContainers.[N].readinessProbe.httpGet.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  spec.template.spec.initContainers.[N].readinessProbe.httpGet.scheme
    string    Scheme to use for connecting to the host. Defaults to HTTP.
    
    Possible enum values:
     - `"HTTP"` means that the scheme used will be http://
     - `"HTTPS"` means that the scheme used will be https://
  spec.template.spec.initContainers.[N].readinessProbe.initialDelaySeconds
    integer    Number of seconds after the container has started before liveness probes are initiated. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  spec.template.spec.initContainers.[N].readinessProbe.periodSeconds
    integer    How often (in seconds) to perform the probe. Default to 10 seconds. Minimum value is 1.
  spec.template.spec.initContainers.[N].readinessProbe.successThreshold
    integer    Minimum consecutive successes for the probe to be considered successful after having failed. Defaults to 1. Must be 1 for liveness and startup. Minimum value is 1.
  spec.template.spec.initContainers.[N].readinessProbe.tcpSocket.host
    string    Optional: Host name to connect to, defaults to the pod IP.
  spec.template.spec.initContainers.[N].readinessProbe.tcpSocket.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  spec.template.spec.initContainers.[N].readinessProbe.timeoutSeconds
    integer    Number of seconds after which the probe times out. Defaults to 1 second. Minimum value is 1. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  spec.template.spec.initContainers.[N].resources.limits.{*}
    string    Limits describes the maximum amount of compute resources allowed. More info: https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/
  spec.template.spec.initContainers.[N].resources.requests.{*}
    string    Requests describes the minimum amount of compute resources required. If Requests is omitted for a container, it defaults to Limits if that is explicitly specified, otherwise to an implementation-defined value. More info: https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/
  spec.template.spec.initContainers.[N].restartPolicy
    string    RestartPolicy defines the restart behavior of individual containers in a pod. This field may only be set for init containers, and the only allowed value is "Always". For non-init containers or when this field is not specified, the restart behavior is defined by the Pod's restart policy and the container type. Setting the RestartPolicy as "Always" for the init container will have the following effect: this init container will be continually restarted on exit until all regular containers have terminated. Once all regular containers have completed, all init containers with restartPolicy "Always" will be shut down. This lifecycle differs from normal init containers and is often referred to as a "sidecar" container. Although this init container still starts in the init container sequence, it does not wait for the container to complete before proceeding to the next init container. Instead, the next init container starts immediately after this init container is started, or after any startupProbe has successfully completed.
  spec.template.spec.initContainers.[N].startupProbe.exec.command.[N]
    array<string>    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  spec.template.spec.initContainers.[N].startupProbe.failureThreshold
    integer    Minimum consecutive failures for the probe to be considered failed after having succeeded. Defaults to 3. Minimum value is 1.
  spec.template.spec.initContainers.[N].startupProbe.httpGet.host
    string    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  spec.template.spec.initContainers.[N].startupProbe.httpGet.httpHeaders.[N].name
    string    The header field name
  spec.template.spec.initContainers.[N].startupProbe.httpGet.httpHeaders.[N].value
    string    The header field value
  spec.template.spec.initContainers.[N].startupProbe.httpGet.path
    string    Path to access on the HTTP server.
  spec.template.spec.initContainers.[N].startupProbe.httpGet.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  spec.template.spec.initContainers.[N].startupProbe.httpGet.scheme
    string    Scheme to use for connecting to the host. Defaults to HTTP.
    
    Possible enum values:
     - `"HTTP"` means that the scheme used will be http://
     - `"HTTPS"` means that the scheme used will be https://
  spec.template.spec.initContainers.[N].startupProbe.initialDelaySeconds
    integer    Number of seconds after the container has started before liveness probes are initiated. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  spec.template.spec.initContainers.[N].startupProbe.periodSeconds
    integer    How often (in seconds) to perform the probe. Default to 10 seconds. Minimum value is 1.
  spec.template.spec.initContainers.[N].startupProbe.successThreshold
    integer    Minimum consecutive successes for the probe to be considered successful after having failed. Defaults to 1. Must be 1 for liveness and startup. Minimum value is 1.
  spec.template.spec.initContainers.[N].startupProbe.tcpSocket.host
    string    Optional: Host name to connect to, defaults to the pod IP.
  spec.template.spec.initContainers.[N].startupProbe.tcpSocket.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  spec.template.spec.initContainers.[N].startupProbe.timeoutSeconds
    integer    Number of seconds after which the probe times out. Defaults to 1 second. Minimum value is 1. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  spec.template.spec.initContainers.[N].stdin
    boolean    Whether this container should allocate a buffer for stdin in the container runtime. If this is not set, reads from stdin in the container will always result in EOF. Default is false.
  spec.template.spec.initContainers.[N].terminationMessagePath
    string    Optional: Path at which the file to which the container's termination message will be written is mounted into the container's filesystem. Message written is intended to be brief final status, such as an assertion failure message. Will be truncated by the node if greater than 4096 bytes. The total message length across all containers will be limited to 12kb. Defaults to /dev/termination-log. Cannot be updated.
  spec.template.spec.initContainers.[N].terminationMessagePolicy
    string    Indicate how the termination message should be populated. File will use the contents of terminationMessagePath to populate the container status message on both success and failure. FallbackToLogsOnError will use the last chunk of container log output if the termination message file is empty and the container exited with an error. The log output is limited to 2048 bytes or 80 lines, whichever is smaller. Defaults to File. Cannot be updated.
    
    Possible enum values:
     - `"FallbackToLogsOnError"` will read the most recent contents of the container logs for the container status message when the container exits with an error and the terminationMessagePath has no contents.
     - `"File"` is the default behavior and will set the container status message to the contents of the container's terminationMessagePath when the container exits.
  spec.template.spec.initContainers.[N].tty
    boolean    Whether this container should allocate a TTY for itself, also requires 'stdin' to be true. Default is false.
  spec.template.spec.initContainers.[N].volumeMounts.[N].extendPathMode
    string    Extend the volume path by appending the pod metadata to the path according to specified  pattern. which provide a way of directory isolation and help prevent the writing conflict between different pods.
  spec.template.spec.initContainers.[N].volumeMounts.[N].mountPath
    string    Path within the container at which the volume should be mounted.
  spec.template.spec.initContainers.[N].volumeMounts.[N].name
    string    This must match the Name of a Volume.
  spec.template.spec.initContainers.[N].volumeMounts.[N].readOnly
    boolean    Mounted read-only if true, read-write otherwise (false or unspecified). Defaults to false.
  spec.template.spec.initContainers.[N].volumeMounts.[N].subPath
    string    Path within the volume from which the container's volume should be mounted. Defaults to "" (volume's root). Absolute paths cannot be used.
  spec.template.spec.initContainers.[N].volumeMounts.[N].subPathExpr
    string    Expanded path within the volume from which the container's volume should be mounted. Behaves similarly to SubPath but environment variable references $(VAR_NAME) are expanded using the container's environment. Defaults to "" (volume's root). SubPathExpr and SubPath are mutually exclusive.
  spec.template.spec.initContainers.[N].workingDir
    string    Container's working directory. If not specified, the container runtime's default will be used, which might be configured in the container image. Cannot be updated. Only absolute paths are supported
  spec.template.spec.restartPolicy
    string    Restart policy for all containers within the pod. One of Always, OnFailure, Never. Default to Always. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle/#restart-policy
    
    Possible enum values:
     - `"Always"`
     - `"Never"`
     - `"OnFailure"`
  spec.template.spec.setHostnameAsFQDN
    boolean    If true the pod's hostname will be configured as the pod's FQDN, rather than the leaf name (the default). In Linux containers, this means setting the FQDN in the hostname field of the kernel (the nodename field of struct utsname). In Windows containers, this means setting the registry value of hostname for the registry key HKEY_LOCAL_MACHINE\SYSTEM\CurrentControlSet\Services\Tcpip\Parameters to FQDN. If a pod does not have FQDN, this has no effect. Default to false.
  spec.template.spec.shareProcessNamespace
    boolean    Share a single process namespace between all of the containers in a pod. When this is set containers will be able to view and signal processes from other containers in the same pod, and the first process in each container will not be assigned PID 1. HostPID and ShareProcessNamespace cannot both be set. Optional: Default to false.
  spec.template.spec.terminationGracePeriodSeconds
    integer    Optional duration in seconds the pod needs to terminate gracefully. May be decreased in delete request. Value must be non-negative integer. The value zero indicates stop immediately via the kill signal (no opportunity to shut down). If this value is nil, the default grace period will be used instead. The grace period is the duration in seconds after the processes running in the pod are sent a termination signal and the time when the processes are forcibly halted with a kill signal. Set this value longer than the expected cleanup time for your process. Defaults to 30 seconds.
  spec.template.spec.volumes.[N].configMap.defaultMode
    integer    defaultMode is optional: mode bits used to set permissions on created files by default. Must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. Defaults to 0644. Directories within the path are not affected by this setting. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  spec.template.spec.volumes.[N].configMap.items.[N].key
    string    key is the key to project.
  spec.template.spec.volumes.[N].configMap.items.[N].mode
    integer    mode is Optional: mode bits used to set permissions on this file. Must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. If not specified, the volume defaultMode will be used. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  spec.template.spec.volumes.[N].configMap.items.[N].path
    string    path is the relative path of the file to map the key to. May not be an absolute path. May not contain the path element '..'. May not start with the string '..'.
  spec.template.spec.volumes.[N].configMap.name
    string    Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  spec.template.spec.volumes.[N].configMap.optional
    boolean    optional specify whether the ConfigMap or its keys must be defined
  spec.template.spec.volumes.[N].downwardAPI.defaultMode
    integer    Optional: mode bits to use on created files by default. Must be a Optional: mode bits used to set permissions on created files by default. Must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. Defaults to 0644. Directories within the path are not affected by this setting. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  spec.template.spec.volumes.[N].downwardAPI.items.[N].fieldRef.apiVersion
    string    Version of the schema the FieldPath is written in terms of, defaults to "v1". Only "v1" is supported currently
  spec.template.spec.volumes.[N].downwardAPI.items.[N].fieldRef.fieldPath
    string    Path of the field to select in the specified API version. Only annotations, labels, uid, name and namespace are supported.
  spec.template.spec.volumes.[N].downwardAPI.items.[N].mode
    integer    Optional: mode bits used to set permissions on this file, must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. If not specified, the volume defaultMode will be used. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  spec.template.spec.volumes.[N].downwardAPI.items.[N].path
    string    Required: Path is the relative path name of the file to be created. Must not be absolute or contain the '..' path. Must be utf-8 encoded. The first item of the relative path must not start with '..'
  spec.template.spec.volumes.[N].downwardAPI.items.[N].resourceFieldRef.containerName
    string    Container name: required for volumes, optional for env vars
  spec.template.spec.volumes.[N].downwardAPI.items.[N].resourceFieldRef.divisor
    string    Specifies the output format of the exposed resources, defaults to "1". If divisor is set to zero or is not set, the configuration is displayed as zero, but actually still use the default "1". More info: https://kubernetes.io/docs/reference/kubernetes-api/common-definitions/quantity/#Quantity
  spec.template.spec.volumes.[N].downwardAPI.items.[N].resourceFieldRef.resource
    string    Required: resource to select, only resources limits and requests (limits.cpu, limits.memory, requests.cpu and requests.memory) are currently supported.
  spec.template.spec.volumes.[N].emptyDir.medium
    string    medium represents what type of storage medium should back this directory. The default is "" which means to use the node's default medium. Must be an empty string (default) or Memory. More info: https://kubernetes.io/docs/concepts/storage/volumes#emptydir
  spec.template.spec.volumes.[N].emptyDir.sizeLimit
    string    sizeLimit is the total amount of local storage required for this EmptyDir volume. The size limit is also applicable for memory medium. The maximum usage on memory medium EmptyDir would be the minimum value between the SizeLimit specified here and the sum of memory limits of all containers in a pod. The default is nil which means that the limit is undefined. It takes effect only when medium is memory. More info: https://kubernetes.io/docs/concepts/storage/volumes/#emptydir
  spec.template.spec.volumes.[N].name
    string    name of the volume. Must be a DNS_LABEL and unique within the pod. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  spec.template.spec.volumes.[N].persistentVolumeClaim.claimName
    string    claimName is the name of a PersistentVolumeClaim in the same namespace as the pod using this volume. More info: https://kubernetes.io/docs/concepts/storage/persistent-volumes#persistentvolumeclaims
  spec.template.spec.volumes.[N].persistentVolumeClaim.readOnly
    boolean    readOnly Will force the ReadOnly setting in VolumeMounts. Default false.
  spec.template.spec.volumes.[N].projected.defaultMode
    integer    defaultMode are the mode bits used to set permissions on created files by default. Must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. Directories within the path are not affected by this setting. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  spec.template.spec.volumes.[N].projected.sources.[N].configMap.items.[N].key
    string    key is the key to project.
  spec.template.spec.volumes.[N].projected.sources.[N].configMap.items.[N].mode
    integer    mode is Optional: mode bits used to set permissions on this file. Must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. If not specified, the volume defaultMode will be used. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  spec.template.spec.volumes.[N].projected.sources.[N].configMap.items.[N].path
    string    path is the relative path of the file to map the key to. May not be an absolute path. May not contain the path element '..'. May not start with the string '..'.
  spec.template.spec.volumes.[N].projected.sources.[N].configMap.name
    string    Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  spec.template.spec.volumes.[N].projected.sources.[N].configMap.optional
    boolean    optional specify whether the ConfigMap or its keys must be defined
  spec.template.spec.volumes.[N].projected.sources.[N].downwardAPI.items.[N].fieldRef.apiVersion
    string    Version of the schema the FieldPath is written in terms of, defaults to "v1". Only "v1" is supported currently
  spec.template.spec.volumes.[N].projected.sources.[N].downwardAPI.items.[N].fieldRef.fieldPath
    string    Path of the field to select in the specified API version. Only annotations, labels, uid, name and namespace are supported.
  spec.template.spec.volumes.[N].projected.sources.[N].downwardAPI.items.[N].mode
    integer    Optional: mode bits used to set permissions on this file, must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. If not specified, the volume defaultMode will be used. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  spec.template.spec.volumes.[N].projected.sources.[N].downwardAPI.items.[N].path
    string    Required: Path is the relative path name of the file to be created. Must not be absolute or contain the '..' path. Must be utf-8 encoded. The first item of the relative path must not start with '..'
  spec.template.spec.volumes.[N].projected.sources.[N].downwardAPI.items.[N].resourceFieldRef.containerName
    string    Container name: required for volumes, optional for env vars
  spec.template.spec.volumes.[N].projected.sources.[N].downwardAPI.items.[N].resourceFieldRef.divisor
    string    Specifies the output format of the exposed resources, defaults to "1". If divisor is set to zero or is not set, the configuration is displayed as zero, but actually still use the default "1". More info: https://kubernetes.io/docs/reference/kubernetes-api/common-definitions/quantity/#Quantity
  spec.template.spec.volumes.[N].projected.sources.[N].downwardAPI.items.[N].resourceFieldRef.resource
    string    Required: resource to select, only resources limits and requests (limits.cpu, limits.memory, requests.cpu and requests.memory) are currently supported.
  spec.template.spec.volumes.[N].projected.sources.[N].secret.items.[N].key
    string    key is the key to project.
  spec.template.spec.volumes.[N].projected.sources.[N].secret.items.[N].mode
    integer    mode is Optional: mode bits used to set permissions on this file. Must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. If not specified, the volume defaultMode will be used. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  spec.template.spec.volumes.[N].projected.sources.[N].secret.items.[N].path
    string    path is the relative path of the file to map the key to. May not be an absolute path. May not contain the path element '..'. May not start with the string '..'.
  spec.template.spec.volumes.[N].projected.sources.[N].secret.name
    string    Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  spec.template.spec.volumes.[N].projected.sources.[N].secret.optional
    boolean    optional field specify whether the Secret or its key must be defined
  spec.template.spec.volumes.[N].secret.defaultMode
    integer    defaultMode is Optional: mode bits used to set permissions on created files by default. Must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. Defaults to 0644. Directories within the path are not affected by this setting. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  spec.template.spec.volumes.[N].secret.items.[N].key
    string    key is the key to project.
  spec.template.spec.volumes.[N].secret.items.[N].mode
    integer    mode is Optional: mode bits used to set permissions on this file. Must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. If not specified, the volume defaultMode will be used. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  spec.template.spec.volumes.[N].secret.items.[N].path
    string    path is the relative path of the file to map the key to. May not be an absolute path. May not contain the path element '..'. May not start with the string '..'.
  spec.template.spec.volumes.[N].secret.optional
    boolean    optional field specify whether the Secret or its keys must be defined
  spec.template.spec.volumes.[N].secret.secretName
    string    secretName is the name of the secret in the pod's namespace to use. More info: https://kubernetes.io/docs/concepts/storage/volumes#secret
  status.availableReplicas
    integer    Total number of available pods (ready for at least minReadySeconds) targeted by this deployment.
  status.collisionCount
    integer    Count of hash collisions for the Deployment. The Deployment controller uses this field as a collision avoidance mechanism when it needs to create the name for the newest ReplicaSet.
  status.conditions.[N].lastTransitionTime
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  status.conditions.[N].lastUpdateTime
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  status.conditions.[N].message
    string    A human readable message indicating details about the transition.
  status.conditions.[N].reason
    string    The reason for the condition's last transition.
  status.conditions.[N].status
    string    Status of the condition, one of True, False, Unknown.
  status.conditions.[N].type
    string    Type of deployment condition.
  status.observedGeneration
    integer    The generation observed by the deployment controller.
  status.readyReplicas
    integer    readyReplicas is the number of pods targeted by this Deployment with a Ready Condition.
  status.replicas
    integer    Total number of non-terminated pods targeted by this deployment (their labels match the selector).
  status.unavailableReplicas
    integer    Total number of unavailable pods targeted by this deployment. This is the total number of pods that are still required for the deployment to have 100% available capacity. They may either be pods that are running but not yet available or pods that still have not been created.
  status.updatedReplicas
    integer    Total number of non-terminated pods targeted by this deployment that have the desired template spec.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "string",
  "kind": "string",
  "metadata": {
    "annotations": {
      "{*}": "string"
    },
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
    "replicas": 0,
    "selector": {
      "matchExpressions": [
        {
          "key": "string",
          "operator": "string",
          "values": [
            "string"
          ]
        }
      ],
      "matchLabels": {
        "{*}": "string"
      }
    },
    "strategy": {
      "rollingUpdate": {
        "maxSurge": "string",
        "maxUnavailable": "string"
      },
      "type": "Recreate"
    },
    "template": {
      "metadata": {
        "annotations": {
          "{*}": "string"
        },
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
        "activeDeadlineSeconds": 0,
        "affinity": {
          "nodeAffinity": {
            "requiredDuringSchedulingIgnoredDuringExecution": {
              "nodeSelectorTerms": [
                {
                  "matchExpressions": [
                    {
                      "key": "string",
                      "operator": "DoesNotExist",
                      "values": [
                        "string"
                      ]
                    }
                  ]
                }
              ]
            }
          },
          "podAntiAffinity": {
            "preferredDuringSchedulingIgnoredDuringExecution": [
              {
                "podAffinityTerm": {
                  "labelSelector": {
                    "matchExpressions": [
                      {
                        "key": "string",
                        "operator": "string",
                        "values": [
                          "string"
                        ]
                      }
                    ],
                    "matchLabels": {
                      "{*}": "string"
                    }
                  },
                  "namespaces": [
                    "string"
                  ],
                  "topologyKey": "string"
                },
                "weight": 0
              }
            ],
            "requiredDuringSchedulingIgnoredDuringExecution": [
              {
                "labelSelector": {
                  "matchExpressions": [
                    {
                      "key": "string",
                      "operator": "string",
                      "values": [
                        "string"
                      ]
                    }
                  ],
                  "matchLabels": {
                    "{*}": "string"
                  }
                },
                "namespaces": [
                  "string"
                ],
                "topologyKey": "string"
              }
            ]
          }
        },
        "containers": [
          {
            "args": [
              "string"
            ],
            "command": [
              "string"
            ],
            "env": [
              {
                "name": "string",
                "value": "string",
                "valueFrom": {
                  "configMapKeyRef": {
                    "key": "string",
                    "name": "string",
                    "optional": true
                  },
                  "fieldRef": {
                    "apiVersion": "string",
                    "fieldPath": "string"
                  },
                  "resourceFieldRef": {
                    "containerName": "string",
                    "divisor": "string",
                    "resource": "string"
                  },
                  "secretKeyRef": {
                    "key": "string",
                    "name": "string",
                    "optional": true
                  }
                }
              }
            ],
            "envFrom": [
              {
                "configMapRef": {
                  "name": "string",
                  "optional": true
                },
                "prefix": "string",
                "secretRef": {
                  "name": "string",
                  "optional": true
                }
              }
            ],
            "image": "string",
            "lifecycle": {
              "postStart": {
                "exec": {
                  "command": [
                    "string"
                  ]
                },
                "httpGet": {
                  "host": "string",
                  "httpHeaders": [
                    {
                      "name": "string",
                      "value": "string"
                    }
                  ],
                  "path": "string",
                  "port": "string",
                  "scheme": "HTTP"
                }
              },
              "preStop": {
                "exec": {
                  "command": [
                    "string"
                  ]
                },
                "httpGet": {
                  "host": "string",
                  "httpHeaders": [
                    {
                      "name": "string",
                      "value": "string"
                    }
                  ],
                  "path": "string",
                  "port": "string",
                  "scheme": "HTTP"
                }
              }
            },
            "livenessProbe": {
              "exec": {
                "command": [
                  "string"
                ]
              },
              "failureThreshold": 0,
              "httpGet": {
                "host": "string",
                "httpHeaders": [
                  {
                    "name": "string",
                    "value": "string"
                  }
                ],
                "path": "string",
                "port": "string",
                "scheme": "HTTP"
              },
              "initialDelaySeconds": 0,
              "periodSeconds": 0,
              "successThreshold": 0,
              "tcpSocket": {
                "host": "string",
                "port": "string"
              },
              "timeoutSeconds": 0
            },
            "name": "string",
            "ports": [
              {
                "containerPort": 0,
                "name": "string",
                "protocol": "SCTP"
              }
            ],
            "readinessProbe": {
              "exec": {
                "command": [
                  "string"
                ]
              },
              "failureThreshold": 0,
              "httpGet": {
                "host": "string",
                "httpHeaders": [
                  {
                    "name": "string",
                    "value": "string"
                  }
                ],
                "path": "string",
                "port": "string",
                "scheme": "HTTP"
              },
              "initialDelaySeconds": 0,
              "periodSeconds": 0,
              "successThreshold": 0,
              "tcpSocket": {
                "host": "string",
                "port": "string"
              },
              "timeoutSeconds": 0
            },
            "resources": {
              "limits": {
                "{*}": "string"
              },
              "requests": {
                "{*}": "string"
              }
            },
            "restartPolicy": "string",
            "startupProbe": {
              "exec": {
                "command": [
                  "string"
                ]
              },
              "failureThreshold": 0,
              "httpGet": {
                "host": "string",
                "httpHeaders": [
                  {
                    "name": "string",
                    "value": "string"
                  }
                ],
                "path": "string",
                "port": "string",
                "scheme": "HTTP"
              },
              "initialDelaySeconds": 0,
              "periodSeconds": 0,
              "successThreshold": 0,
              "tcpSocket": {
                "host": "string",
                "port": "string"
              },
              "timeoutSeconds": 0
            },
            "stdin": true,
            "terminationMessagePath": "string",
            "terminationMessagePolicy": "FallbackToLogsOnError",
            "tty": true,
            "volumeMounts": [
              {
                "extendPathMode": "string",
                "mountPath": "string",
                "name": "string",
                "readOnly": true,
                "subPath": "string",
                "subPathExpr": "string"
              }
            ],
            "workingDir": "string"
          }
        ],
        "dnsConfig": {
          "nameservers": [
            "string"
          ],
          "options": [
            {
              "name": "string",
              "value": "string"
            }
          ],
          "searches": [
            "string"
          ]
        },
        "dnsPolicy": "Default",
        "extraEphemeralStorage": {
          "sizeInGiB": 0
        },
        "hostAliases": [
          {
            "hostnames": [
              "string"
            ],
            "ip": "string"
          }
        ],
        "hostname": "string",
        "imagePullSecrets": [
          {
            "name": "string"
          }
        ],
        "initContainers": [
          {
            "args": [
              "string"
            ],
            "command": [
              "string"
            ],
            "env": [
              {
                "name": "string",
                "value": "string",
                "valueFrom": {
                  "configMapKeyRef": {
                    "key": "string",
                    "name": "string",
                    "optional": true
                  },
                  "fieldRef": {
                    "apiVersion": "string",
                    "fieldPath": "string"
                  },
                  "resourceFieldRef": {
                    "containerName": "string",
                    "divisor": "string",
                    "resource": "string"
                  },
                  "secretKeyRef": {
                    "key": "string",
                    "name": "string",
                    "optional": true
                  }
                }
              }
            ],
            "envFrom": [
              {
                "configMapRef": {
                  "name": "string",
                  "optional": true
                },
                "prefix": "string",
                "secretRef": {
                  "name": "string",
                  "optional": true
                }
              }
            ],
            "image": "string",
            "lifecycle": {
              "postStart": {
                "exec": {
                  "command": [
                    "string"
                  ]
                },
                "httpGet": {
                  "host": "string",
                  "httpHeaders": [
                    {
                      "name": "string",
                      "value": "string"
                    }
                  ],
                  "path": "string",
                  "port": "string",
                  "scheme": "HTTP"
                }
              },
              "preStop": {
                "exec": {
                  "command": [
                    "string"
                  ]
                },
                "httpGet": {
                  "host": "string",
                  "httpHeaders": [
                    {
                      "name": "string",
                      "value": "string"
                    }
                  ],
                  "path": "string",
                  "port": "string",
                  "scheme": "HTTP"
                }
              }
            },
            "livenessProbe": {
              "exec": {
                "command": [
                  "string"
                ]
              },
              "failureThreshold": 0,
              "httpGet": {
                "host": "string",
                "httpHeaders": [
                  {
                    "name": "string",
                    "value": "string"
                  }
                ],
                "path": "string",
                "port": "string",
                "scheme": "HTTP"
              },
              "initialDelaySeconds": 0,
              "periodSeconds": 0,
              "successThreshold": 0,
              "tcpSocket": {
                "host": "string",
                "port": "string"
              },
              "timeoutSeconds": 0
            },
            "name": "string",
            "ports": [
              {
                "containerPort": 0,
                "name": "string",
                "protocol": "SCTP"
              }
            ],
            "readinessProbe": {
              "exec": {
                "command": [
                  "string"
                ]
              },
              "failureThreshold": 0,
              "httpGet": {
                "host": "string",
                "httpHeaders": [
                  {
                    "name": "string",
                    "value": "string"
                  }
                ],
                "path": "string",
                "port": "string",
                "scheme": "HTTP"
              },
              "initialDelaySeconds": 0,
              "periodSeconds": 0,
              "successThreshold": 0,
              "tcpSocket": {
                "host": "string",
                "port": "string"
              },
              "timeoutSeconds": 0
            },
            "resources": {
              "limits": {
                "{*}": "string"
              },
              "requests": {
                "{*}": "string"
              }
            },
            "restartPolicy": "string",
            "startupProbe": {
              "exec": {
                "command": [
                  "string"
                ]
              },
              "failureThreshold": 0,
              "httpGet": {
                "host": "string",
                "httpHeaders": [
                  {
                    "name": "string",
                    "value": "string"
                  }
                ],
                "path": "string",
                "port": "string",
                "scheme": "HTTP"
              },
              "initialDelaySeconds": 0,
              "periodSeconds": 0,
              "successThreshold": 0,
              "tcpSocket": {
                "host": "string",
                "port": "string"
              },
              "timeoutSeconds": 0
            },
            "stdin": true,
            "terminationMessagePath": "string",
            "terminationMessagePolicy": "FallbackToLogsOnError",
            "tty": true,
            "volumeMounts": [
              {
                "extendPathMode": "string",
                "mountPath": "string",
                "name": "string",
                "readOnly": true,
                "subPath": "string",
                "subPathExpr": "string"
              }
            ],
            "workingDir": "string"
          }
        ],
        "restartPolicy": "Always",
        "setHostnameAsFQDN": true,
        "shareProcessNamespace": true,
        "terminationGracePeriodSeconds": 0,
        "volumes": [
          {
            "configMap": {
              "defaultMode": 0,
              "items": [
                {
                  "key": "string",
                  "mode": 0,
                  "path": "string"
                }
              ],
              "name": "string",
              "optional": true
            },
            "downwardAPI": {
              "defaultMode": 0,
              "items": [
                {
                  "fieldRef": {
                    "apiVersion": "string",
                    "fieldPath": "string"
                  },
                  "mode": 0,
                  "path": "string",
                  "resourceFieldRef": {
                    "containerName": "string",
                    "divisor": "string",
                    "resource": "string"
                  }
                }
              ]
            },
            "emptyDir": {
              "medium": "string",
              "sizeLimit": "string"
            },
            "name": "string",
            "persistentVolumeClaim": {
              "claimName": "string",
              "readOnly": true
            },
            "projected": {
              "defaultMode": 0,
              "sources": [
                {
                  "configMap": {
                    "items": [
                      {
                        "key": "string",
                        "mode": 0,
                        "path": "string"
                      }
                    ],
                    "name": "string",
                    "optional": true
                  },
                  "downwardAPI": {
                    "items": [
                      {
                        "fieldRef": {
                          "apiVersion": "string",
                          "fieldPath": "string"
                        },
                        "mode": 0,
                        "path": "string",
                        "resourceFieldRef": {
                          "containerName": "string",
                          "divisor": "string",
                          "resource": "string"
                        }
                      }
                    ]
                  },
                  "secret": {
                    "items": [
                      {
                        "key": "string",
                        "mode": 0,
                        "path": "string"
                      }
                    ],
                    "name": "string",
                    "optional": true
                  }
                }
              ]
            },
            "secret": {
              "defaultMode": 0,
              "items": [
                {
                  "key": "string",
                  "mode": 0,
                  "path": "string"
                }
              ],
              "optional": true,
              "secretName": "string"
            }
          }
        ]
      }
    }
  },
  "status": {
    "availableReplicas": 0,
    "collisionCount": 0,
    "conditions": [
      {
        "lastTransitionTime": "string",
        "lastUpdateTime": "string",
        "message": "string",
        "reason": "string",
        "status": "string",
        "type": "string"
      }
    ],
    "observedGeneration": 0,
    "readyReplicas": 0,
    "replicas": 0,
    "unavailableReplicas": 0,
    "updatedReplicas": 0
  }
}
```
### Successful response example (HTTP 201)

```json
{
  "apiVersion": "cci/v2",
  "kind": "Deployment",
  "metadata": {
    "annotations": {
      "tenant.cci.io/tenant-id": "08a2c8ef8d80d4152ff8c001d0281c03"
    },
    "creationTimestamp": "2025-03-15T03:21:21Z",
    "generation": 1,
    "name": "test",
    "namespace": "auto-test-converged-namespace",
    "resourceVersion": "35683068",
    "uid": "8dec57b8-f29c-4f2e-8c29-748026a24dca"
  },
  "spec": {
    "replicas": 1,
    "selector": {
      "matchLabels": {
        "app": "deploy-example"
      }
    },
    "strategy": {
      "rollingUpdate": {
        "maxSurge": "100%",
        "maxUnavailable": "25%"
      },
      "type": "RollingUpdate"
    },
    "template": {
      "metadata": {
        "annotations": {
          "deployment.cci.io/pod-template-uid": "f6281275-3b14-4d74-8d84-92ce980ee8d1"
        },
        "creationTimestamp": null,
        "labels": {
          "app": "deploy-example",
          "cci.io/origin-template-hash": "65c85b6cb5"
        }
      },
      "spec": {
        "affinity": {
          "podAntiAffinity": {
            "preferredDuringSchedulingIgnoredDuringExecution": [
              {
                "podAffinityTerm": {
                  "labelSelector": {
                    "matchExpressions": [
                      {
                        "key": "app",
                        "operator": "In",
                        "values": [
                          "deploy-example"
                        ]
                      }
                    ],
                    "matchLabels": {
                      "cci.io/origin-template-hash": "65c85b6cb5"
                    }
                  },
                  "topologyKey": "topology.kubernetes.io/zone"
                },
                "weight": 100
              }
            ]
          }
        },
        "containers": [
          {
            "image": "library/nginx:stable-alpine-perl",
            "name": "deploy-example",
            "resources": {
              "limits": {
                "cpu": "250m",
                "memory": "256Mi"
              },
              "requests": {
                "cpu": "250m",
                "memory": "256Mi"
              }
            },
            "terminationMessagePath": "/dev/termination-log",
            "terminationMessagePolicy": "File"
          }
        ],
        "dnsPolicy": "Default",
        "imagePullSecrets": [
          {
            "name": "imagepull-secret"
          }
        ],
        "restartPolicy": "Always",
        "terminationGracePeriodSeconds": 30
      }
    }
  },
  "status": {}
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
    "replicas": 0,
    "selector": {
      "matchExpressions": [
        {
          "key": "string",
          "operator": "string",
          "values": [
            "string"
          ]
        }
      ],
      "matchLabels": {
        "{*}": "string"
      }
    },
    "strategy": {
      "rollingUpdate": {
        "maxSurge": "string",
        "maxUnavailable": "string"
      },
      "type": "Recreate"
    },
    "template": {
      "metadata": {
        "annotations": {
          "{*}": "string"
        },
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
        "activeDeadlineSeconds": 0,
        "affinity": {
          "nodeAffinity": {
            "requiredDuringSchedulingIgnoredDuringExecution": {
              "nodeSelectorTerms": [
                {
                  "matchExpressions": [
                    {
                      "key": "string",
                      "operator": "DoesNotExist",
                      "values": [
                        "string"
                      ]
                    }
                  ]
                }
              ]
            }
          },
          "podAntiAffinity": {
            "preferredDuringSchedulingIgnoredDuringExecution": [
              {
                "podAffinityTerm": {
                  "labelSelector": {
                    "matchExpressions": [
                      {
                        "key": "string",
                        "operator": "string",
                        "values": [
                          "string"
                        ]
                      }
                    ],
                    "matchLabels": {
                      "{*}": "string"
                    }
                  },
                  "namespaces": [
                    "string"
                  ],
                  "topologyKey": "string"
                },
                "weight": 0
              }
            ],
            "requiredDuringSchedulingIgnoredDuringExecution": [
              {
                "labelSelector": {
                  "matchExpressions": [
                    {
                      "key": "string",
                      "operator": "string",
                      "values": [
                        "string"
                      ]
                    }
                  ],
                  "matchLabels": {
                    "{*}": "string"
                  }
                },
                "namespaces": [
                  "string"
                ],
                "topologyKey": "string"
              }
            ]
          }
        },
        "containers": [
          {
            "args": [
              "string"
            ],
            "command": [
              "string"
            ],
            "env": [
              {
                "name": "string",
                "value": "string",
                "valueFrom": {
                  "configMapKeyRef": {
                    "key": "string",
                    "name": "string",
                    "optional": true
                  },
                  "fieldRef": {
                    "apiVersion": "string",
                    "fieldPath": "string"
                  },
                  "resourceFieldRef": {
                    "containerName": "string",
                    "divisor": "string",
                    "resource": "string"
                  },
                  "secretKeyRef": {
                    "key": "string",
                    "name": "string",
                    "optional": true
                  }
                }
              }
            ],
            "envFrom": [
              {
                "configMapRef": {
                  "name": "string",
                  "optional": true
                },
                "prefix": "string",
                "secretRef": {
                  "name": "string",
                  "optional": true
                }
              }
            ],
            "image": "string",
            "lifecycle": {
              "postStart": {
                "exec": {
                  "command": [
                    "string"
                  ]
                },
                "httpGet": {
                  "host": "string",
                  "httpHeaders": [
                    {
                      "name": "string",
                      "value": "string"
                    }
                  ],
                  "path": "string",
                  "port": "string",
                  "scheme": "HTTP"
                }
              },
              "preStop": {
                "exec": {
                  "command": [
                    "string"
                  ]
                },
                "httpGet": {
                  "host": "string",
                  "httpHeaders": [
                    {
                      "name": "string",
                      "value": "string"
                    }
                  ],
                  "path": "string",
                  "port": "string",
                  "scheme": "HTTP"
                }
              }
            },
            "livenessProbe": {
              "exec": {
                "command": [
                  "string"
                ]
              },
              "failureThreshold": 0,
              "httpGet": {
                "host": "string",
                "httpHeaders": [
                  {
                    "name": "string",
                    "value": "string"
                  }
                ],
                "path": "string",
                "port": "string",
                "scheme": "HTTP"
              },
              "initialDelaySeconds": 0,
              "periodSeconds": 0,
              "successThreshold": 0,
              "tcpSocket": {
                "host": "string",
                "port": "string"
              },
              "timeoutSeconds": 0
            },
            "name": "string",
            "ports": [
              {
                "containerPort": 0,
                "name": "string",
                "protocol": "SCTP"
              }
            ],
            "readinessProbe": {
              "exec": {
                "command": [
                  "string"
                ]
              },
              "failureThreshold": 0,
              "httpGet": {
                "host": "string",
                "httpHeaders": [
                  {
                    "name": "string",
                    "value": "string"
                  }
                ],
                "path": "string",
                "port": "string",
                "scheme": "HTTP"
              },
              "initialDelaySeconds": 0,
              "periodSeconds": 0,
              "successThreshold": 0,
              "tcpSocket": {
                "host": "string",
                "port": "string"
              },
              "timeoutSeconds": 0
            },
            "resources": {
              "limits": {
                "{*}": "string"
              },
              "requests": {
                "{*}": "string"
              }
            },
            "restartPolicy": "string",
            "startupProbe": {
              "exec": {
                "command": [
                  "string"
                ]
              },
              "failureThreshold": 0,
              "httpGet": {
                "host": "string",
                "httpHeaders": [
                  {
                    "name": "string",
                    "value": "string"
                  }
                ],
                "path": "string",
                "port": "string",
                "scheme": "HTTP"
              },
              "initialDelaySeconds": 0,
              "periodSeconds": 0,
              "successThreshold": 0,
              "tcpSocket": {
                "host": "string",
                "port": "string"
              },
              "timeoutSeconds": 0
            },
            "stdin": true,
            "terminationMessagePath": "string",
            "terminationMessagePolicy": "FallbackToLogsOnError",
            "tty": true,
            "volumeMounts": [
              {
                "extendPathMode": "string",
                "mountPath": "string",
                "name": "string",
                "readOnly": true,
                "subPath": "string",
                "subPathExpr": "string"
              }
            ],
            "workingDir": "string"
          }
        ],
        "dnsConfig": {
          "nameservers": [
            "string"
          ],
          "options": [
            {
              "name": "string",
              "value": "string"
            }
          ],
          "searches": [
            "string"
          ]
        },
        "dnsPolicy": "Default",
        "extraEphemeralStorage": {
          "sizeInGiB": 0
        },
        "hostAliases": [
          {
            "hostnames": [
              "string"
            ],
            "ip": "string"
          }
        ],
        "hostname": "string",
        "imagePullSecrets": [
          {
            "name": "string"
          }
        ],
        "initContainers": [
          {
            "args": [
              "string"
            ],
            "command": [
              "string"
            ],
            "env": [
              {
                "name": "string",
                "value": "string",
                "valueFrom": {
                  "configMapKeyRef": {
                    "key": "string",
                    "name": "string",
                    "optional": true
                  },
                  "fieldRef": {
                    "apiVersion": "string",
                    "fieldPath": "string"
                  },
                  "resourceFieldRef": {
                    "containerName": "string",
                    "divisor": "string",
                    "resource": "string"
                  },
                  "secretKeyRef": {
                    "key": "string",
                    "name": "string",
                    "optional": true
                  }
                }
              }
            ],
            "envFrom": [
              {
                "configMapRef": {
                  "name": "string",
                  "optional": true
                },
                "prefix": "string",
                "secretRef": {
                  "name": "string",
                  "optional": true
                }
              }
            ],
            "image": "string",
            "lifecycle": {
              "postStart": {
                "exec": {
                  "command": [
                    "string"
                  ]
                },
                "httpGet": {
                  "host": "string",
                  "httpHeaders": [
                    {
                      "name": "string",
                      "value": "string"
                    }
                  ],
                  "path": "string",
                  "port": "string",
                  "scheme": "HTTP"
                }
              },
              "preStop": {
                "exec": {
                  "command": [
                    "string"
                  ]
                },
                "httpGet": {
                  "host": "string",
                  "httpHeaders": [
                    {
                      "name": "string",
                      "value": "string"
                    }
                  ],
                  "path": "string",
                  "port": "string",
                  "scheme": "HTTP"
                }
              }
            },
            "livenessProbe": {
              "exec": {
                "command": [
                  "string"
                ]
              },
              "failureThreshold": 0,
              "httpGet": {
                "host": "string",
                "httpHeaders": [
                  {
                    "name": "string",
                    "value": "string"
                  }
                ],
                "path": "string",
                "port": "string",
                "scheme": "HTTP"
              },
              "initialDelaySeconds": 0,
              "periodSeconds": 0,
              "successThreshold": 0,
              "tcpSocket": {
                "host": "string",
                "port": "string"
              },
              "timeoutSeconds": 0
            },
            "name": "string",
            "ports": [
              {
                "containerPort": 0,
                "name": "string",
                "protocol": "SCTP"
              }
            ],
            "readinessProbe": {
              "exec": {
                "command": [
                  "string"
                ]
              },
              "failureThreshold": 0,
              "httpGet": {
                "host": "string",
                "httpHeaders": [
                  {
                    "name": "string",
                    "value": "string"
                  }
                ],
                "path": "string",
                "port": "string",
                "scheme": "HTTP"
              },
              "initialDelaySeconds": 0,
              "periodSeconds": 0,
              "successThreshold": 0,
              "tcpSocket": {
                "host": "string",
                "port": "string"
              },
              "timeoutSeconds": 0
            },
            "resources": {
              "limits": {
                "{*}": "string"
              },
              "requests": {
                "{*}": "string"
              }
            },
            "restartPolicy": "string",
            "startupProbe": {
              "exec": {
                "command": [
                  "string"
                ]
              },
              "failureThreshold": 0,
              "httpGet": {
                "host": "string",
                "httpHeaders": [
                  {
                    "name": "string",
                    "value": "string"
                  }
                ],
                "path": "string",
                "port": "string",
                "scheme": "HTTP"
              },
              "initialDelaySeconds": 0,
              "periodSeconds": 0,
              "successThreshold": 0,
              "tcpSocket": {
                "host": "string",
                "port": "string"
              },
              "timeoutSeconds": 0
            },
            "stdin": true,
            "terminationMessagePath": "string",
            "terminationMessagePolicy": "FallbackToLogsOnError",
            "tty": true,
            "volumeMounts": [
              {
                "extendPathMode": "string",
                "mountPath": "string",
                "name": "string",
                "readOnly": true,
                "subPath": "string",
                "subPathExpr": "string"
              }
            ],
            "workingDir": "string"
          }
        ],
        "restartPolicy": "Always",
        "setHostnameAsFQDN": true,
        "shareProcessNamespace": true,
        "terminationGracePeriodSeconds": 0,
        "volumes": [
          {
            "configMap": {
              "defaultMode": 0,
              "items": [
                {
                  "key": "string",
                  "mode": 0,
                  "path": "string"
                }
              ],
              "name": "string",
              "optional": true
            },
            "downwardAPI": {
              "defaultMode": 0,
              "items": [
                {
                  "fieldRef": {
                    "apiVersion": "string",
                    "fieldPath": "string"
                  },
                  "mode": 0,
                  "path": "string",
                  "resourceFieldRef": {
                    "containerName": "string",
                    "divisor": "string",
                    "resource": "string"
                  }
                }
              ]
            },
            "emptyDir": {
              "medium": "string",
              "sizeLimit": "string"
            },
            "name": "string",
            "persistentVolumeClaim": {
              "claimName": "string",
              "readOnly": true
            },
            "projected": {
              "defaultMode": 0,
              "sources": [
                {
                  "configMap": {
                    "items": [
                      {
                        "key": "string",
                        "mode": 0,
                        "path": "string"
                      }
                    ],
                    "name": "string",
                    "optional": true
                  },
                  "downwardAPI": {
                    "items": [
                      {
                        "fieldRef": {
                          "apiVersion": "string",
                          "fieldPath": "string"
                        },
                        "mode": 0,
                        "path": "string",
                        "resourceFieldRef": {
                          "containerName": "string",
                          "divisor": "string",
                          "resource": "string"
                        }
                      }
                    ]
                  },
                  "secret": {
                    "items": [
                      {
                        "key": "string",
                        "mode": 0,
                        "path": "string"
                      }
                    ],
                    "name": "string",
                    "optional": true
                  }
                }
              ]
            },
            "secret": {
              "defaultMode": 0,
              "items": [
                {
                  "key": "string",
                  "mode": 0,
                  "path": "string"
                }
              ],
              "optional": true,
              "secretName": "string"
            }
          }
        ]
      }
    }
  },
  "status": {
    "availableReplicas": 0,
    "collisionCount": 0,
    "conditions": [
      {
        "lastTransitionTime": "string",
        "lastUpdateTime": "string",
        "message": "string",
        "reason": "string",
        "status": "string",
        "type": "string"
      }
    ],
    "observedGeneration": 0,
    "readyReplicas": 0,
    "replicas": 0,
    "unavailableReplicas": 0,
    "updatedReplicas": 0
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
