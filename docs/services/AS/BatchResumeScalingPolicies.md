# BatchResumeScalingPolicies

批量启用、停用或者删除弹性伸缩策略。单次最多批量操作伸缩策略个数为20。

- 云服务：AS（AS）
- 接口版本：v1
- 请求方式：`POST 02 /autoscaling-api/v1/{{project_id}}/scaling_policies/action`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --action
    required    string    body    批量操作伸缩策略action标识：删除：delete。启用：resume。停止：pause。
  --scaling_policy_id.[N]
    required    array<string>    body    伸缩策略ID。
  --delete_alarm
    optional    string    body    是否删除告警策略使用的告警规则。可选值为yes或no，默认为no。 只有action为delete时，该字段才生效。
  --force_delete
    optional    string    body    是否强制删除伸缩策略。默认为no，可选值为yes或no。只有action为delete时，该字段才生效。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AS BatchResumeScalingPolicies --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AS BatchResumeScalingPolicies --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": "value",
    "delete_alarm": "value",
    "force_delete": "value",
    "scaling_policy_id": [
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
hcloud AS BatchResumeScalingPolicies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
