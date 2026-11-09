# CreateAiOps

该接口用于创建一个集群检测任务。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/ai-ops`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    **参数解释**：
    指定操作的集群ID。获取方法请参见[获取集群ID](css_03_0101.xml)。
    **约束限制**：
    不涉及
    **取值范围**：
    集群ID。
    **默认取值**：
    不涉及
  --alarm.level
    optional    string    body    **参数解释**：
    报告发送风险类别，当前功能已废弃。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --alarm.smn_topic
    optional    string    body    **参数解释**：
    报告发送主题，当前功能已废弃。
    **约束限制**：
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
  --check_type
    optional    string    body    **参数解释**：
    检测类型
    **约束限制**：
    不涉及
    **取值范围**：
    - full_detection  全量检测项
    - unavailability_detection 集群不可用检测项
    - partial_detection 全量检测项中选取其中部分检测项进行检测，具体检测项需要设置check_items
    
    **默认取值**：
    不涉及
  --description
    optional    string    body    **参数解释**：
    检测报告描述，支持自定义检测描述
    **约束限制**：
    不涉及
    **取值范围**：
    0~255个字符
    **默认取值**：
    不涉及
  --name
    optional    string    body    **参数解释**：
    检测报告名称，支持自定义检测名。
    **约束限制**：
    不涉及
    **取值范围**：
    4～64个字符，只能包含数字、字母、中划线和下划线，且必须以字母开头。
    **默认取值**：
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CSS CreateAiOps/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS CreateAiOps/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "alarm": {
      "level": "ES-Test-new",
      "smn_topic": "ES-Test-new"
    },
    "check_items": [
      {}
    ],
    "check_type": "ES-Test-new",
    "description": "string",
    "name": "string"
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
hcloud CSS CreateAiOps/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
