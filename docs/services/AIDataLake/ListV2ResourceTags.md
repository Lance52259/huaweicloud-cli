# ListV2ResourceTags

查询资源的标签。用于查询资源的标签，返回对应资源的标签。此接口为同步接口，无配套使用接口和特殊场景。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/{{resource_type}}/{{resource_id}}/tags`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_id
    required    string    path    **参数解释**：标签关联的资源ID。
    **约束限制**：不能为空。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  --resource_type
    required    string    path    **参数解释**：端点引擎类型列表。
    **约束限制**：不能为空。
    **取值范围**：
      - aidatalake-workspace：工作空间。
      - aidatalake-endpoint-ray：Ray引擎端点。
      - aidatalake-endpoint-aura：Aura引擎端点。
      - aidatalake-endpoint-spark：Spark引擎端点。
      - aidatalake-endpoint-flink：Flink引擎端点。
      - aidatalake-compute：计算资源。
    **默认取值**：不涉及。
  --limit
    optional    integer    query    **参数解释**：查询记录数。
    **约束限制**：不涉及。
    **取值范围**：1~1000。
    **默认取值**：1000。
  --offset
    optional    integer    query    **参数解释**：偏移量，表示从此偏移量开始查询。
    **约束限制**：不涉及。
    **取值范围**：0~1000000000。
    **默认取值**：0。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake ListV2ResourceTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake ListV2ResourceTags --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value",
    "resource_id": "0b5633ba2b904511ad514346f4d23d4b",
    "resource_type": "aidatalake-workspace"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake ListV2ResourceTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tags.[N].key
    string    **参数解释**：资源标签的键。
    **约束限制**：不能以空格开头或结尾，也不能以_sys_开头。
    **取值范围**：长度1~128的多语言字母、空格、数字、下划线、点、冒号、斜杠、等号、加号、减号、@符号组合。
    **默认取值**：不涉及。
  tags.[N].value
    string    **参数解释**：资源标签的值。
    **约束限制**：不涉及。
    **取值范围**：长度0~255的多语言字母、空格、数字、下划线、点、冒号、斜杠、等号、加号、减号、@符号组合。
    **默认取值**：不涉及。
  sys_tags.[N].key
    string    **参数解释**：系统标签键。
    **约束限制**：不涉及。
    **取值范围**：目前仅支持 _sys_enterprise_project_id。
    **默认取值**：不涉及。
  sys_tags.[N].value
    string    **参数解释**：系统标签值。企业项目ID，获取方法，请参见[获取企业项目ID](aidatalake_02_0042.xml)。
    **约束限制**：不涉及。
    **取值范围**：长度为1~64个字符，由英文字母、数字和中划线组成。
    **默认取值**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "sys_tags": [
    {
      "key": "_sys_enterprise_project_id",
      "value": "01049549-82cd-4b2b-9733-ddb94350c125"
    }
  ],
  "tags": [
    {
      "key": "key1",
      "value": "value1"
    }
  ]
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
### 错误响应示例（HTTP 408）

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred",
  "solution_msg": "Try again later. If the problem persists, contact technical support."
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
