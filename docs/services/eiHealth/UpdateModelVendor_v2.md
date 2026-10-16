# UpdateModelVendor

更新模型供应商。

- 云服务：eiHealth（eiHealth）
- 接口版本：v2
- 请求方式：`PUT /v1/{{project_id}}/model-vendors/{{vendor_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --vendor_id
    required    string    path    **参数解释**：
    模型供应商ID。
    **约束限制**：
    不涉及
    **取值范围**：
    仅支持字母、数字、中划线和下划线，长度为[1-128]个字符。
    **默认取值**：
    不涉及
  --auth_info.ak
    optional    string    body    **参数解释**：
    ak。
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度为[1-1024]。
    **默认取值**：
    不涉及
  --auth_info.api_key
    optional    string    body    **参数解释**：
    api_key。
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度为[1-1024]。
    **默认取值**：
    不涉及
  --auth_info.sk
    optional    string    body    **参数解释**：
    sk。
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度为[1-1024]。
    **默认取值**：
    不涉及
  --auth_type
    optional    string    body    **参数解释**：
    鉴权类型。
    **约束限制**：
    不涉及
    **取值范围**：
    * api_key：API Key
    **默认取值**：
    不涉及
  --description
    optional    string    body    **参数解释**：
    模型供应商描述。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --name
    optional    string    body    **参数解释**：
    模型供应商名称。
    **约束限制**：
    不涉及
    **取值范围**：
    支持中英文、数字、下划线、中划线、空格，长度2-64。
    **默认取值**：
    不涉及
  --name_en
    optional    string    body    **参数解释**：
    模型供应商英文名称。
    **约束限制**：
    不涉及
    **取值范围**：
    支持英文、数字、下划线、中划线、空格，长度2-64。
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud eiHealth UpdateModelVendor/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth UpdateModelVendor/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "auth_info": {
      "ak": "value",
      "api_key": "value",
      "sk": "value"
    },
    "auth_type": "value",
    "description": "value",
    "name": "value",
    "name_en": "value"
  },
  "path": {
    "project_id": "value",
    "vendor_id": "value"
  }
}
```

```bash
hcloud eiHealth UpdateModelVendor/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
