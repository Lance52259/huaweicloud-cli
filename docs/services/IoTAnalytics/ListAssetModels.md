# ListAssetModels

获取资产模型列表

- 云服务：IoTAnalytics（IoTAnalytics）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/asset-models`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --filter
    optional    string    query    过滤条件 示例： {"key":"xxx"} {"key1":"xxx","key2":"xxx"} {"key":{"eq|like":"xxx"}} {"key":{"in":["xxx","xxx"]}} {"or":{"key1":"xxx","key2":{"eq|like":"xxx"},"key3":{"in":["xxx","xxx"]}}} {"and":{"key1":"xxx","key2":{"eq|like":"xxx"},"key3":{"in":["xxx","xxx"]}}} 支持的key： asset_model_id，name，display_name，job_id 注意： job_id只支持contain过滤 {"job_id":{"contain":"xxx"}}
  --limit
    optional    integer    query    每页记录数
  --offset
    optional    integer    query    页码
```

## 请求示例

```bash
hcloud IoTAnalytics ListAssetModels --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数
  asset_models.[N].asset_model_id
    string    模型ID
  asset_models.[N].name
    string    模型名称
  asset_models.[N].display_name
    string    模型显示名称
  asset_models.[N].properties.[N]
    array<string>    属性集
  asset_models.[N].analyses.[N]
    array<string>    分析任务集
  asset_models.[N].created_time
    string    创建时间
  asset_models.[N].modified_time
    string    修改时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "asset_models": [
    {
      "analyses": [
        {
          "aggregate": {
            "expression": {
              "formula": "string",
              "formulas": [
                {
                  "formula": "string",
                  "name": "string"
                }
              ],
              "time_range": "1m|5m|15m|1h"
            },
            "inputs": [
              {
                "name": "string",
                "property_reference": {
                  "asset_model_id": "string",
                  "property_name": "string",
                  "type": "this|single|children"
                }
              }
            ],
            "output_property": "string",
            "outputs": [
              {
                "name": "string",
                "output_asset_model_id": "string",
                "output_property": "string"
              }
            ],
            "schedule": {
              "period": "1m|5m|15m|1h"
            }
          },
          "analysis_id": "string",
          "display_name": "string",
          "name": "string",
          "stream": {
            "inputs": [
              {
                "name": "string",
                "property_reference": {
                  "asset_model_id": "string",
                  "property_name": "string",
                  "type": "this|single|children"
                }
              }
            ],
            "job_id": "string",
            "outputs": [
              {
                "name": "string",
                "output_property": "string"
              }
            ]
          },
          "transform": {
            "expression": {
              "formula": "string",
              "formulas": [
                {
                  "formula": "string",
                  "name": "string"
                }
              ]
            },
            "inputs": [
              {
                "name": "string",
                "property_reference": {
                  "asset_model_id": "string",
                  "property_name": "string",
                  "type": "this|single|children"
                }
              }
            ],
            "output_property": "string",
            "outputs": [
              {
                "name": "string",
                "output_asset_model_id": "string",
                "output_property": "string"
              }
            ]
          },
          "type": "transform|aggregate|stream"
        }
      ],
      "asset_model_id": "string",
      "created_time": "string",
      "display_name": "string",
      "modified_time": "string",
      "name": "string",
      "properties": [
        {
          "data_schema": {
            "data_type": "string",
            "max": 0,
            "max_length": 0,
            "min": 0,
            "min_length": 0
          },
          "display_name": "string",
          "is_tag": true,
          "name": "string",
          "property_id": "string",
          "source_type": "static|measurement|analysis",
          "unit": "string",
          "value": 0
        }
      ]
    }
  ],
  "count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
