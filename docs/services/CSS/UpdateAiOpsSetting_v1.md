# UpdateAiOpsSetting

CSS服务提供智能运维功能的定时检测，支持每日定时检测集群的潜在风险。此接口用于设置智能运维定时检测。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/ai-ops/setting`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    **参数解释**：
    指定查询的集群ID。获取方法请参见[获取集群ID](css_03_0101.xml)。
    **约束限制**：
    不涉及
    **取值范围**：
    集群ID。
    **默认取值**：
    不涉及
  --check_type
    required    string    body    **参数解释**：
    检测类型。
    **约束限制**：
    不涉及
    **取值范围**：
    - full_detection：  全量检测项。
    - unavailability_detection： 集群不可用检测项。
    - partial_detection： 全量检测项中选取其中部分检测项进行检测，具体检测项需要设置check_items。
    **默认取值**：
    不涉及
  --period
    required    string    body    **参数解释**：
    智能运维自动检测时间，格式为时间加时区，例如："00:00 GMT+08:00"。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --check_items.[N]
    optional    array<string>    body    **参数解释**：
    全量检测项中选取其中部分检测项进行检测，输入检测项列表。
    **约束限制**：
    当check_type为partial_detection时有效
    **取值范围**：
    通过智能运维ShowAiOpsDetector获取最新支持的检测项，输入检测项id字符串列表
    **默认取值**：
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CSS UpdateAiOpsSetting/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS UpdateAiOpsSetting/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "check_items": [
      {}
    ],
    "check_type": "string",
    "period": "string"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CSS UpdateAiOpsSetting/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
