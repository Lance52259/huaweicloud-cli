# ListV2ProjectTags

查询指定项目关联的标签列表。此接口为同步接口，无配套使用接口和特殊场景。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/{{resource_type}}/tags`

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
  --use_predefine_tags
    required    boolean    query    **参数解释**：使用预定义标签。
    **约束限制**：不涉及。
    **取值范围**：
      - true：使用。
      - false：不使用。
    **默认取值**：false。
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
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake ListV2ProjectTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake ListV2ProjectTags --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value",
    "resource_type": "value"
  },
  "query": {
    "engine_types.[N]": [
      "value1"
    ],
    "limit": 1,
    "offset": 1,
    "use_predefine_tags": true
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake ListV2ProjectTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
