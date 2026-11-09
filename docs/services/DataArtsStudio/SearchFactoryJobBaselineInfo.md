# SearchFactoryJobBaselineInfo

批量查询作业是否为基线任务及关联的基线信息。该接口返回的基线归属信息依赖每日基线实例的生成，在基线实例生成前，返回的基线信息列表为空，需等待基线实例生成后方可获取到完整的基线归属信息。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/factory/aiops/job-baseline-info`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --X-Project-Id
    optional    string    header    项目ID，获取方法请参见[项目ID和账号ID](projectid_accountid.xml)。
    
    多project场景采用AK/SK认证的接口请求，则该字段必选。
  --job_ids.[N]
    required    array<string>    body    **参数解释**：
    待查询的作业ID列表。
    **约束限制**：
    必须传入。
    **取值范围**：
    列表元素个数为1~100个，每个元素长度为1~64个字符。
    **默认取值**：
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsStudio SearchFactoryJobBaselineInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio SearchFactoryJobBaselineInfo --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "job_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsStudio SearchFactoryJobBaselineInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].job_id
    string    **参数解释**：
    作业ID。
    **取值范围**：
    长度为1~64个字符。
  [N].job_name
    string    **参数解释**：
    作业名称。如果作业不存在或不在当前工作空间内，则为空。
    **取值范围**：
    长度为1~1024个字符。
  [N].baselines.[N].baseline_id
    string    **参数解释**：
    基线ID。
    **取值范围**：
    长度为1~64个字符。
  [N].baselines.[N].baseline_name
    string    **参数解释**：
    基线名称。
    **取值范围**：
    长度为1~1024个字符。
  [N].baselines.[N].sla_time
    integer    **参数解释**：
    基线承诺时间，单位毫秒。
    **取值范围**：
    不涉及。
  [N].baselines.[N].exp_time
    integer    **参数解释**：
    基线预警时间，单位毫秒。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "baselines": [
      {
        "baseline_id": "b001",
        "baseline_name": "基线A",
        "exp_time": 1730408400000,
        "sla_time": 1730409600000
      }
    ],
    "job_id": "123456",
    "job_name": "job_test_01"
  },
  {
    "baselines": [],
    "job_id": "123457",
    "job_name": "job_test_02"
  }
]
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLF.6279",
  "error_msg": "参数不合法"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
