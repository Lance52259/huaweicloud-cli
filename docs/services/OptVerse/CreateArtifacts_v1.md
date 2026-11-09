# CreateArtifacts

创建产物中心产物。

- 云服务：OptVerse（OptVerse）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/chats/{{chat_id}}/artifacts`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --chat_id
    required    string    path    **参数解释**：
    对话ID。
    **约束限制**：
    不涉及
    **取值范围**：
    仅支持字母、数字、中划线和下划线，长度为[1-128]个字符。
    **默认取值**：
    不涉及
  --filenames.[N]
    required    array<string>    body    **参数解释**：
    文件名称。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围为[1-128]个字符。
    **默认取值**：
    不涉及
  --stage_name
    required    string    body    **参数解释**：
    绑定状态。
    **约束限制**：
    不涉及
    **取值范围**：
    * requirement_analyzer：构建需求文档。
    * modeling：构建数学模型。
    * data：校验模型数据。
    * solver：求解数学模型。
    * report：业务辅助分析。
    * business_planner：构建需求文档
    * data_agent：原始数据处理
    * vrp：路径规划求解
    * predict_step1：解析任务意图
    * predict_step2：探查数据面貌
    * predict_step3：生成算法模型
    * predict_step4：总结分析报告
    **默认取值**：
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud OptVerse CreateArtifacts/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OptVerse CreateArtifacts/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "filenames": [
      {}
    ],
    "stage_name": "requirement_analyzer"
  },
  "path": {
    "chat_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud OptVerse CreateArtifacts/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
