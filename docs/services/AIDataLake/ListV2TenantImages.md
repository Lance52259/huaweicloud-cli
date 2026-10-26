# ListV2TenantImages

查询自定义镜像列表。用户可查询已创建的自定义镜像列表。此接口为同步接口，无配套使用接口和特殊场景。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/images`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --category
    optional    string    query    **参数解释**：通过自定义镜像分类检索。
    **约束限制**：不涉及。
    **取值范围**：
      - RAY_BASIC：基于Ray构建的自定义镜像。
      - SPARK_JOB：基于SparkJob构建的自定义镜像。
      - SPARK_SQL：基于SparkSql构建的自定义镜像。
      - FLINK_JOB：基于FlinkJob构建的自定义镜像。
      - AURA_JOB：基于AuraJobV2构建的自定义镜像。
    **默认取值**：不涉及。
  --id
    optional    string    query    **参数解释**：镜像id检索。可通过[查询自定义镜像列表](ListV2TenantImages.xml)获取镜像ID。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --limit
    optional    integer    query    **参数解释**：分页大小。
    **约束限制**：不涉及。
    **取值范围**：1~1000。
    **默认取值**：100。
  --name
    optional    string    query    **参数解释**：通过镜像名搜索。
    **约束限制**：不涉及。
    **取值范围**：由中文字符、英文字母、数字、中划线和下划线组成，长度为0~128个字符。
    **默认取值**：不涉及。
  --namespace
    optional    string    query    **参数解释**：通过镜像组织搜索。
    **约束限制**：不涉及。
    **取值范围**：由英文字母、数字、中划线和下划线组成，长度为0~64个字符。
    **默认取值**：不涉及。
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
  --visibility
    optional    string    query    **参数解释**：可见性检索的参数。
    **约束限制**：不涉及。
    **取值范围**：
      - PRIVATE：私有，用户自己创建的。
      - PUBLIC：公共，查询所有公共的，包括其他用户创建的。
      - ALL：所有的。
    **默认取值**：默认为空，不填表示不限制。当前用户下包括PRIVATE和PUBLIC的，不包括其他用户创建的。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake ListV2TenantImages --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake ListV2TenantImages --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "category": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "namespace": "value",
    "offset": 1,
    "order_by": "value",
    "sort_by": "value",
    "visibility": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake ListV2TenantImages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
