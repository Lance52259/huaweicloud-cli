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


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
