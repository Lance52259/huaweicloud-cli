# ListV2TagResources

通过标签查询资源列表。此接口为同步接口，无配套使用接口和特殊场景。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/{{resource_type}}/resource-instances/filter`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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
  --engine_types.[N]
    optional    array<string>    query    **参数解释**：端点引擎类型列表。取值包括：
      - AuraJob：AuraJob引擎。
      - SparkSql：SparkSql引擎。
      - SparkJob：SparkJob引擎。
      - FlinkJob：FlinkJob引擎。
      - AuraJobV2：AuraJobV2引擎。
      - RayCluster：RayCluster引擎。
      - RayJob：RayJob引擎。
      - RayService：RayService引擎。
    **约束限制**：不涉及。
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
  --matches.[N].key
    optional    string    body    **参数解释**：固定字典值。
    **约束限制**：不涉及。
    **取值范围**：resource_name，表示资源名称。
    **默认取值**：不涉及。
  --matches.[N].value
    optional    string    body    **参数解释**：基于“key”对应字段的前缀匹配值。
    **约束限制**：最大255个字符。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --sys_tags.[N].key
    optional    string    body    **参数解释**：系统标签的键。
    **约束限制**：不涉及。
    **取值范围**：目前仅支持 _sys_enterprise_project_id。
    **默认取值**：不涉及。
  --sys_tags.[N].values.[N]
    optional    array<string>    body    **参数解释**：系统标签的值列表，即企业项目ID列表。企业项目ID可通过[获取企业项目ID](aidatalake_02_0042.xml)获取。
    **约束限制**：不涉及。
  --tags.[N].key
    optional    string    body    **参数解释**：资源标签的键。
    **约束限制**：不涉及。
    **取值范围**：长度1~128的多语言字母、空格、数字、下划线、点、冒号、斜杠、等号、加号、减号、@符号组合。
    **默认取值**：不涉及。
  --tags.[N].values.[N]
    optional    array<string>    body    **参数解释**：资源标签的值列表。
    **约束限制**：最大20个字符串。每个字符串最大255个字符。
  --without_any_tag
    optional    boolean    body    **参数解释**：不包含任意一个标签。
    **约束限制**：不涉及。
    **取值范围**：
      - true：查询不包含任意一个标签的资源，此时忽略“tags”过滤字段。
      - false：该条件不生效，即返回所有资源或按“tags”，“matches”等条件过滤。
    **默认取值**：不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake ListV2TagResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake ListV2TagResources --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "matches": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "sys_tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "without_any_tag": true
  },
  "path": {
    "project_id": "value",
    "resource_type": "value"
  },
  "query": {
    "engine_types.[N]": [
      "value1"
    ],
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake ListV2TagResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
