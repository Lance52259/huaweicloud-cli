# ListV2TenantImageVersions

查询自定义镜像版本列表。用户可查询指定镜像下的所有版本信息。此接口为同步接口，无配套使用接口和特殊场景。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/images/{{image_id}}/versions`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --image_id
    required    string    path    **参数解释**：镜像ID。可通过[查询自定义镜像列表]获取镜像ID(ListV2TenantImages.xml)。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  --architectures
    optional    string    query    **参数解释**：镜像架构，多个架构用逗号分隔。
    **约束限制**：不涉及。
    **取值范围**：
      - x86_64：x86架构。
      - aarch64：ARM架构。
    **默认取值**：不涉及
  --endpoint_id
    optional    string    query    **参数解释**：端点ID，用于查询过滤端点支持的镜像版本。可通过[查询端点列表](ListV2Endpoints.xml)获取端点ID。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  --limit
    optional    integer    query    **参数解释**：分页大小。
    **约束限制**：不涉及。
    **取值范围**：1~1000。
    **默认取值**：100。
  --offset
    optional    integer    query    **参数解释**：偏移量，表示从此偏移量开始查询。
    **约束限制**：不涉及。
    **取值范围**：0~1000000000。
    **默认取值**：0。
  --order_by
    optional    string    query    **参数解释**：排序方式。
    **约束限制**：不涉及。
    **取值范围**：
      - ASC：递增排序。
      - DESC：递减排序。
    **默认取值**：DESC。
  --sort_by
    optional    string    query    **参数解释**：指定排序字段。
    **约束限制**：不涉及。
    **取值范围**：
      - CREATE_TIME：创建时间，使用UTC时间，ISO 8601格式，yyyy-MM-dd'T'HH:mm:ss.SSSXXX，例如：2025-01-10T03:37:12.000+00:00。
      - UPDATE_TIME：更新时间，使用UTC时间，ISO 8601格式，yyyy-MM-dd'T'HH:mm:ss.SSSXXX，例如：2025-01-10T03:37:12.000+00:00。
    **默认取值**：CREATE_TIME。
  --tenantId
    optional    string    query    **参数解释**：租户ID，用于标识租户。可通过IAM服务或控制台获取租户ID。获取方式请参见[获取账号、IAM用户、项目、用户组、委托的名称和ID](iam_01_0023.xml)。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --type
    optional    string    query    **参数解释**：镜像版本类型。
    **约束限制**：不涉及。
    **取值范围**：
      - STABLE：稳定版本。
      - RECOMMEND：推荐版本。
      - BETA：测试版本。
    **默认取值**：不涉及
  --version
    optional    string    query    **参数解释**：镜像版本名称（TAG）。
    **约束限制**：不涉及。
    **取值范围**：长度为2~32的英文字符、数字、中划线、点和下划线的组合。
    **默认取值**：不涉及。
  --workspace_id
    optional    string    query    **参数解释**：工作空间ID，用于查询过滤工作空间支持的镜像版本。可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。
    **取值范围**：长度为1~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake ListV2TenantImageVersions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake ListV2TenantImageVersions --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "image_id": "value"
  },
  "query": {
    "architectures": "value",
    "endpoint_id": "value",
    "limit": 1,
    "offset": 1,
    "order_by": "value",
    "sort_by": "value",
    "tenantId": "value",
    "type": "value",
    "version": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake ListV2TenantImageVersions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释**：自定义镜像版本总记录数。
    **取值范围**：最小值为0，最大值为100000。
  image_versions.[N].version_id
    string    **参数解释**：镜像版本ID。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
  image_versions.[N].image_version
    string    **参数解释**：镜像版本。
    **取值范围**：支持英文字母、数字、小数点、斜杠、冒号、下划线和连字符，长度2~32个字符。
  image_versions.[N].category
    string    **参数解释**：镜像分类。
    **取值范围**：
      - RAY_BASIC：基于Ray构建的自定义镜像。
      - SPARK_JOB：基于SparkJob构建的自定义镜像。
      - SPARK_SQL：基于SparkSql构建的自定义镜像。
      - FLINK_JOB：基于FlinkJob构建的自定义镜像。
      - AURA_JOB：基于AuraJobV2构建的自定义镜像。
  image_versions.[N].image_registry
    string    **参数解释**：镜像域名。
    **取值范围**：支持英文字母、数字、小数点及连字符，长度0~255个字符。
  image_versions.[N].image_namespace
    string    **参数解释**：镜像命名空间。
    **取值范围**：由英文字母、数字、中划线和下划线组成，长度0~64个字符。
  image_versions.[N].image_name
    string    **参数解释**：镜像名。
    **取值范围**：由中文字符、英文字母、数字、中划线和下划线组成，长度0~128个字符。
  image_versions.[N].architectures.[N]
    array<string>    **参数解释**：镜像支持的架构列表，取值包括：x86_64（x86架构）、aarch64（ARM架构）。
  image_versions.[N].container_softwares.[N].name
    string    **参数解释**：软件名称。
    **约束限制**：不涉及。
    **取值范围**：支持英文字母、数字、小数点、下划线和连字符，2~32个字符。
    **默认取值**：不涉及。
  image_versions.[N].container_softwares.[N].version
    string    **参数解释**：软件版本。
    **约束限制**：不涉及。
    **取值范围**：支持英文字母、数字、小数点、下划线和连字符，2~32个字符。
    **默认取值**：不涉及。
  image_versions.[N].status
    string    **参数解释**：镜像版本状态。
    **取值范围**：
      - AVAILABLE：可用。
      - UNAVAILABLE：不可用。
      - UNKNOWN：未知。
  image_versions.[N].status
    string    **参数解释**：镜像版本状态。
    **取值范围**：
      - AVAILABLE：可用。
      - UNAVAILABLE：不可用。
      - UNKNOWN：未知。
  image_versions.[N].type
    string    **参数解释**：镜像版本类型。
    **取值范围**：
      - STABLE：稳定版本。
      - RECOMMEND：推荐版本。
      - BETA：测试版本。
  image_versions.[N].type
    string    **参数解释**：版本类型。
    **约束限制**：不涉及。
    **取值范围**：
      - STABLE：稳定版本。
      - RECOMMEND：推荐版本。
      - BETA：测试版本。
    **默认取值**：不涉及。
  image_versions.[N].visibility
    string    **参数解释**：镜像版本可见性。
    **取值范围**：
      - PRIVATE：私有，仅工作空间内可见。
      - PUBLIC：公共，所有工作空间可见。
  image_versions.[N].create_time
    string    **参数解释**：自定义镜像版本创建时间，使用UTC时间，ISO 8601格式，yyyy-MM-dd'T'HH:mm:ss.SSSXXX，例如：2025-01-10T03:37:12.000+00:00。
    **取值范围**：不涉及。
  image_versions.[N].create_time
    string    **参数解释**：资源创建时间。
    **取值范围**：ISO 8601格式，yyyy-MM-dd'T'HH:mm:ss.SSSZ，UTC时间。
  image_versions.[N].update_time
    string    **参数解释**：自定义镜像版本更新时间，使用UTC时间，ISO 8601格式，yyyy-MM-dd'T'HH:mm:ss.SSSXXX，例如：2025-01-10T03:37:12.000+00:00。
    **取值范围**：不涉及。
  image_versions.[N].update_time
    string    **参数解释**：资源更新时间。
    **取值范围**：ISO 8601格式，yyyy-MM-dd'T'HH:mm:ss.SSSZ，UTC时间。
  image_versions.[N].description
    string    **参数解释**：镜像版本描述。
    **取值范围**：支持中文字符、英文字母、数字及常用符号（不允许输入感叹号、小于号、大于号、等号、与号、双引号、单引号），长度0~2000个字符。
  image_versions.[N].base_image_id
    string    **参数解释**：关联的预置基础镜像ID。
    **约束限制**：Spark类型自定义镜像时必填。
    **取值范围**：支持英文字母、数字及中划线，长度0~64个字符。
    **默认取值**：不涉及。
  image_versions.[N].base_image_version_id
    string    **参数解释**：关联的预置基础镜像版本ID。
    **约束限制**：Spark类型自定义镜像时必填。
    **取值范围**：支持英文字母、数字及中划线，长度0~64个字符。
    **默认取值**：不涉及。
  image_versions.[N].image_snapshot
    string    **参数解释**：匹配到的镜像快照信息，无快照时为null。
    **约束限制**：不涉及。
  image_versions.[N].image_snapshot.id
    string    **参数解释**：镜像快照记录ID。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  image_versions.[N].image_snapshot.image_id
    string    **参数解释**：镜像ID。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  image_versions.[N].image_snapshot.image_version_id
    string    **参数解释**：镜像版本ID。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  image_versions.[N].image_snapshot.name
    string    **参数解释**：镜像快照名称（用户指定）。
    **约束限制**：不涉及。
    **取值范围**：以小写字母开头，小写字母、数字、中划线（-）组成，小写字母或数字结尾的1到190字符的字符串。
    **默认取值**：不涉及。
  image_versions.[N].image_snapshot.image_address
    string    **参数解释**：镜像完整地址（含registry/namespace/name:version）。
    **约束限制**：不涉及。
    **取值范围**：支持英文字母、数字、小数点、冒号、斜杠及连字符，长度为0~1024个字符。
    **默认取值**：不涉及。
  image_versions.[N].image_snapshot.image_name
    string    **参数解释**：镜像名称。
    **约束限制**：不涉及。
    **取值范围**：支持英文字母、数字、小数点、斜杠、冒号、下划线和连字符，长度为0~128个字符。
    **默认取值**：不涉及。
  image_versions.[N].image_snapshot.image_version
    string    **参数解释**：镜像版本。
    **约束限制**：不涉及。
    **取值范围**：支持英文字母、数字、小数点、冒号、下划线和连字符，长度为0~1024个字符。
    **默认取值**：不涉及。
  image_versions.[N].image_snapshot.status
    string    **参数解释**：镜像快照状态。
    **约束限制**：不涉及。
    **取值范围**：
      - Creating：创建中。
      - Available：可用。
      - Unavailable：不可用。
    **默认取值**：不涉及。
  image_versions.[N].image_snapshot.image_snapshot_size
    integer    **参数解释**：快照大小，单位GiB。
    **约束限制**：不涉及。
    **取值范围**：20~400。
    **默认取值**：不涉及。
  image_versions.[N].image_snapshot.creation_mode
    string    **参数解释**：创建方式。
    **约束限制**：不涉及。
    **取值范围**：
      - Created：直接创建。
      - Associated：关联CCI已有快照。
    **默认取值**：不涉及。
  image_versions.[N].image_snapshot.reserved_days
    integer    **参数解释**：镜像快照保留天数。超过保留天数自动失效，0表示永久保留。
    **约束限制**：不涉及。
    **取值范围**：0~65536。
    **默认取值**：不涉及。
  image_versions.[N].image_snapshot.expire_time
    string    **参数解释**：镜像快照超期时间，null表示永久有效。使用UTC时间，ISO 8601格式，yyyy-MM-dd'T'HH:mm:ss.SSSXXX，例如：2025-01-10T03:37:12.000+00:00。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  image_versions.[N].image_snapshot.expire_time
    string    **参数解释**：超期时间，null表示永久有效。使用UTC时间，ISO 8601格式，例如：2025-01-10T03:37:12.000+00:00。
    **取值范围**：不涉及。
  image_versions.[N].image_snapshot.failed_message
    string    **参数解释**：镜像快照失效的提示信息。
    **约束限制**：不涉及。
    **取值范围**：支持中文字符、英文字母、数字及常用符号，长度为0~65535个字符。
    **默认取值**：不涉及。
  image_versions.[N].image_snapshot.create_time
    string    **参数解释**：创建时间，使用UTC时间，ISO 8601格式，yyyy-MM-dd'T'HH:mm:ss.SSSXXX，例如：2025-01-10T03:37:12.000+00:00。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  image_versions.[N].image_snapshot.create_time
    string    **参数解释**：资源创建时间。
    **取值范围**：ISO 8601格式，yyyy-MM-dd'T'HH:mm:ss.SSSZ，UTC时间。
  image_versions.[N].image_snapshot.update_time
    string    **参数解释**：更新时间，使用UTC时间，ISO 8601格式，yyyy-MM-dd'T'HH:mm:ss.SSSXXX，例如：2025-01-10T03:37:12.000+00:00。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  image_versions.[N].image_snapshot.update_time
    string    **参数解释**：资源更新时间。
    **取值范围**：ISO 8601格式，yyyy-MM-dd'T'HH:mm:ss.SSSZ，UTC时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "image_versions": [
    {
      "architectures": [
        "x86_64"
      ],
      "base_image_id": "string",
      "base_image_version_id": "string",
      "category": "string",
      "container_softwares": [
        {
          "name": "jdk",
          "version": "1.8"
        }
      ],
      "create_time": {},
      "description": "string",
      "image_name": "string",
      "image_namespace": "string",
      "image_registry": "string",
      "image_snapshot": {
        "create_time": {},
        "creation_mode": "Created",
        "expire_time": {},
        "failed_message": "string",
        "id": "string",
        "image_address": "string",
        "image_id": "string",
        "image_name": "string",
        "image_snapshot_size": 0,
        "image_version": "string",
        "image_version_id": "string",
        "name": "string",
        "reserved_days": 0,
        "status": "Available",
        "update_time": {}
      },
      "image_version": "string",
      "status": {},
      "type": {},
      "update_time": {},
      "version_id": "string",
      "visibility": "string"
    }
  ],
  "total": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AIDataLake.00010151",
  "error_msg": "Parameter value is invalid.",
  "solution_msg": "Please input valid parameter value."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AIDataLake.01011003",
  "error_msg": "auth token not exists in header",
  "solution_msg": "Please check if auth token is included in the request header."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "AIDataLake.01011005",
  "error_msg": "current account has no permission",
  "solution_msg": "Please connect administrators to add permission."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AIDataLake.01010001",
  "error_msg": "Internal system error",
  "solution_msg": "Contact operations for analysis."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
