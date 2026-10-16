# CreateFunctionVersion

发布函数版本。

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/fgs/functions/{{function_urn}}/versions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --function_urn
    required    string    path    函数的URN，详细解释见FunctionGraph函数模型的描述。
  --description
    optional    string    body    发布版本描述
  --digest
    optional    string    body    md5键值
  --version
    optional    string    body    发布版本名称
```

## 请求示例

1. 执行 `hcloud FunctionGraph CreateFunctionVersion --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud FunctionGraph CreateFunctionVersion --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "digest": "value",
    "version": "value"
  },
  "path": {
    "function_urn": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud FunctionGraph CreateFunctionVersion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  func_urn
    string    函数的URN（Uniform Resource Name），唯一标识函数。
  func_name
    string    函数名称。
  domain_id
    string    域名id。
  namespace
    string    租户的project id。
  project_name
    string    租户的project name。
  package
    string    函数所属的分组Package，用于用户针对函数的自定义分组。
  runtime
    string    FunctionGraph函数的执行环境
    Java8: Java语言8版本。
    Java11: Java语言11版本。
    Java17: Java语言17版本（当前仅支持华北-乌兰察布二零二）
    Python2.7: Python语言2.7版本。
    Python3.6: Pyton语言3.6版本。
    Python3.9: Python语言3.9版本。
    Python3.10: Python语言3.10版本。
    Go1.8: Go语言1.8版本。
    Go1.x: Go语言1.x版本。
    Node.js6.10: Nodejs语言6.10版本。
    Node.js8.10: Nodejs语言8.10版本。
    Node.js10.16: Nodejs语言10.16版本。
    Node.js12.13: Nodejs语言12.13版本。
    Node.js14.18: Nodejs语言14.18版本。
    Node.js16.17: Nodejs语言16.17版本。
    Node.js18.15: Nodejs语言18.15版本。
    C#(.NET Core 2.0): C#语言2.0版本。
    C#(.NET Core 2.1): C#语言2.1版本。
    C#(.NET Core 3.1): C#语言3.1版本。
    C#(.NET Core 6.0): C#语言6.0版本（当前仅支持华北-乌兰察布二零二）。
    Custom: 自定义运行时。
    PHP7.3: Php语言7.3版本。
    PHP8.3: Php语言8.3版本。
    Cangjie1.0：仓颉语言1.0版本。
    http: HTTP函数。
    Custom Image: 自定义镜像函数。
  timeout
    integer    函数执行超时时间，超时函数将被强行停止，范围3～259200秒。
  handler
    string    函数执行入口
    规则：xx.xx，必须包含“. ”
    举例：对于node.js函数：myfunction.handler，则表示函数的文件名为myfunction.js，执行的入口函数名为handler。
  memory_size
    integer    函数消耗的内存。
    单位M。
    取值范围为：128、256、512、768、1024、1280、1536、1792、2048、2560、3072、3584、4096。
    最小值为128，最大值为4096。
  cpu
    integer    函数占用的cpu资源。
    单位为millicore（1 core=1000 millicores）。
    取值与MemorySize成比例，默认是128M内存占0.1个核（100 millicores）。
  code_type
    string    函数代码类型，取值有5种。
    inline: UI在线编辑代码。
    zip: 函数代码为zip包。
    obs: 函数代码来源于obs存储。
    jar: 函数代码为jar包，主要针对Java函数。
    Custom-Image-Swr: 函数代码来源与SWR自定义镜像。
  code_url
    string    当CodeType为obs时，该值为函数代码包在OBS上的地址，CodeType为其他值时，该字段为空。
  code_filename
    string    函数的文件名，当CodeType为jar/zip时必须提供该字段，inline和obs不需要提供。
  code_size
    integer    函数大小，单位：字节。
  user_data
    string    用户自定义的name/value信息。 在函数中使用的参数。 举例：如函数要访问某个主机，可以设置自定义参数：Host={host_ip}，最多定义20个，总长度不超过4KB。
  encrypted_user_data
    string    用户自定义的name/value信息，用于需要加密的配置。
  digest
    string    函数代码SHA512 hash值，用于判断函数是否变化。
  version
    string    函数版本号，由系统自动生成，规则：vYYYYMMDD-HHMMSS（v+年月日-时分秒）。
  image_name
    string    函数版本的内部标识。
  xrole
    string    函数配置委托。需要IAM支持，并在IAM界面创建委托，当函数需要访问其他服务时，必须提供该字段。配置后用户可以通过函数执行入口方法中的context参数获取具有委托中权限的token、ak、sk，用于访问其他云服务。如果用户函数不访问任何云服务，则不用提供委托名称。
  app_xrole
    string    函数执行委托。可为函数执行单独配置执行委托，这将减小不必要的性能损耗；不单独配置执行委托时，函数执行和函数配置将使用同一委托。
  description
    string    函数描述。
  version_description
    string    函数版本描述。
  last_modified
    string    函数最后一次更新时间。
  func_vpc.domain_id
    string    域名id。
  func_vpc.namespace
    string    租户的project id。
  func_vpc.vpc_name
    string    虚拟私有云名称。
  func_vpc.vpc_id
    string    虚拟私有云唯一标识。
  func_vpc.subnet_name
    string    子网名称。
  func_vpc.subnet_id
    string    子网编号。
  func_vpc.cidr
    string    子网掩码。
  func_vpc.gateway
    string    网关。
  func_vpc.security_groups.[N]
    array<string>    安全组
  func_vpc.is_safety
    boolean    是否开启安全访问。开启时，需要您自行配置VPCEP网络但可以提供更安全的VPC连接访问并打通内网域名。注意：开启后无法关闭。
  mount_config.mount_user.user_id
    integer    用户ID(-1~65534的非0整数)
  mount_config.mount_user.user_group_id
    integer    用户组ID(-1~65534的非0整数)
  mount_config.func_mounts.[N].mount_type
    string    挂载类型(sfs/sfsTurbo/ecs)，func_mounts非空时必选。
  mount_config.func_mounts.[N].mount_resource
    string    挂载资源ID（对应云服务ID），func_mounts非空时必选。
  mount_config.func_mounts.[N].mount_share_path
    string    远端挂载路径（例如192.168.0.12:/data），如果mount_type为ecs，必选。
  mount_config.func_mounts.[N].local_mount_path
    string    函数访问路径，func_mounts非空时必选。
  strategy_config.concurrency
    integer    单函数最大实例数，v1取值0和-1，v2取值-1到1000
    -1代表该函数实例数无限制
    0代表该函数被禁用
  strategy_config.concurrent_num
    integer    单实例并发数，v2版本才支持，取值1到1000
  dependencies.[N].id
    string    依赖包版本ID。
  dependencies.[N].owner
    string    依赖包属主的domainId。
  dependencies.[N].link
    string    依赖包在OBS上的链接。
  dependencies.[N].runtime
    string    FunctionGraph函数的执行环境
    Java8: Java语言8版本。
    Java11: Java语言11版本。
    Java17: Java语言17版本（当前仅支持华北-乌兰察布二零二）
    Python2.7: Python语言2.7版本。
    Python3.6: Pyton语言3.6版本。
    Python3.9: Python语言3.9版本。
    Python3.10: Python语言3.10版本。
    Go1.8: Go语言1.8版本。
    Go1.x: Go语言1.x版本。
    Node.js6.10: Nodejs语言6.10版本。
    Node.js8.10: Nodejs语言8.10版本。
    Node.js10.16: Nodejs语言10.16版本。
    Node.js12.13: Nodejs语言12.13版本。
    Node.js14.18: Nodejs语言14.18版本。
    Node.js16.17: Nodejs语言16.17版本。
    Node.js18.15: Nodejs语言18.15版本。
    C#(.NET Core 2.0): C#语言2.0版本。
    C#(.NET Core 2.1): C#语言2.1版本。
    C#(.NET Core 3.1): C#语言3.1版本。
    C#(.NET Core 6.0): C#语言6.0版本（当前仅支持华北-乌兰察布二零二）。
    Custom: 自定义运行时。
    PHP7.3: Php语言7.3版本。
    PHP8.3: Php语言8.3版本。
    Cangjie1.0：仓颉语言1.0版本。
    http: HTTP函数。
    Custom Image: 自定义镜像函数。
  dependencies.[N].etag
    string    依赖包的md5值
  dependencies.[N].size
    integer    依赖包大小。
  dependencies.[N].name
    string    依赖包名称。
  dependencies.[N].description
    string    依赖包描述。
  dependencies.[N].file_name
    string    依赖包文件名，如果创建方式为zip时。
  dependencies.[N].version
    integer    依赖包版本编号。
  dependencies.[N].dep_id
    string    依赖包ID
  dependencies.[N].last_modified
    integer    依赖包最后一次更新时间。
  initializer_handler
    string    函数初始化入口，规则：xx.xx，必须包含“. ”。当配置初始化函数时，此参数必填。
    举例：对于node.js函数：myfunction.initializer，则表示函数的文件名为myfunction.js，初始化的入口函数名为initializer。
  initializer_timeout
    integer    初始化超时时间，超时函数将被强行停止，范围1～300秒。当配置初始化函数时，此参数必填。
  pre_stop_handler
    string    函数预停止函数的入口，规则：xx.xx，必须包含“. ”。
    举例：对于node.js函数：myfunction.pre_stop_handler，则表示函数的文件名为myfunction.js，初始化的入口函数名为pre_stop_handler。
  pre_stop_timeout
    integer    初始化超时时间，超时函数将被强行停止，范围1～90秒。
  enterprise_project_id
    string    企业项目ID，在企业用户创建函数时必填。
  long_time
    boolean    是否允许进行长时间超时设置。
  log_group_id
    string    自定义日志查询组id
  log_stream_id
    string    自定义日志查询流id
  type
    string    v2表示为正式版本,v1为废弃版本。
  enable_dynamic_memory
    boolean    是否允许动态内存配置
  function_async_config.max_async_event_age_in_seconds
    integer    消息最大存活时长，取值范围[60，86400]。单位：秒。
  function_async_config.max_async_retry_attempts
    integer    异步调用失败后的最大重试次数，默认值为3。取值范围[0，8]。
  function_async_config.destination_config.on_success.destination
    string    目标类型。
    
    - OBS：通知到OBS服务。
    - SMN：通知到SMN服务。
    - DIS：通知到DIS服务。
    - FunctionGraph： 通知到函数服务。
  function_async_config.destination_config.on_success.param
    string    通知目标服务对应参数,json字符串。
    
    - OBS：包含bucket桶，对象目录前缀prefix，对象默认expires过期时间[0~365]天，0默认不过期。
    - SMN：包含smn 主题topic_urn。
    - DIS：包含DIS 通道名stream_name。
    - FunctionGraph：包含func_urn，函数urn
  function_async_config.destination_config.on_failure.destination
    string    目标类型。
    
    - OBS：通知到OBS服务。
    - SMN：通知到SMN服务。
    - DIS：通知到DIS服务。
    - FunctionGraph： 通知到函数服务。
  function_async_config.destination_config.on_failure.param
    string    通知目标服务对应参数,json字符串。
    
    - OBS：包含bucket桶，对象目录前缀prefix，对象默认expires过期时间[0~365]天，0默认不过期。
    - SMN：包含smn 主题topic_urn。
    - DIS：包含DIS 通道名stream_name。
    - FunctionGraph：包含func_urn，函数urn
  function_async_config.created_time
    string    异步调用配置的创建时间。
  function_async_config.last_modified
    string    异步调用配置的最后更改时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code_filename": "inline.js",
  "code_size": 272,
  "code_type": "inline",
  "cpu": 300,
  "digest": "faa825575c45437cddd4e369bea69893bcbe195d478178462ad90984fe72993f3f59d15f41c5373f807f3e05fb9af322c55dabeb16565c386e402413458e6068",
  "domain_id": "14ee2e3501124efcbca7998baa24xxxx",
  "func_code": {},
  "func_name": "test",
  "func_urn": "urn:fss:xxxxxxxxx:7aad83af3e8d42e99ac194e8419e2c9b:function:default:test",
  "handler": "test.handler",
  "image_name": "latest-191025153727@zehht",
  "last_modified": "2019-10-25T15:37:27+08:00",
  "last_modified_utc": 1571989047,
  "memory_size": 128,
  "namespace": "46b6f338fc3445b8846c71dfb1fbxxxx",
  "package": "default",
  "project_name": "xxxxx",
  "runtime": "Node.js6.10",
  "strategy_config": {
    "concurrency": 0
  },
  "timeout": 3,
  "version": "latest"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "FSS.1051",
  "error_msg": "Not found the function"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
