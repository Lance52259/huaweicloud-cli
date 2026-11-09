# UpdateLtsConfig

将实例日志与LTS日志流关联，后台将自动上传实例日志到关联的LTS日志流里。
关联成功后，会产生一定费用，具体计费可参考云日志服务（LTS）的定价详情。
系统会为当前选择的日志流创建对应日志类型的结构化配置。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/logs/lts-configs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --lts_configs.[N].instance_id
    required    string    body    实例ID，可以调用“[查询实例列表和详情](x-wc://file=zh-cn_topic_0000001369935045.xml)”接口获取。如果未申请实例，可以调用“[创建实例](x-wc://file=zh-cn_topic_0000001369734929.xml)”接口创建。
  --lts_configs.[N].log_type
    required    string    body    LTS日志类型，不能为空，具有以下日志类型。
    - audit_log
  --lts_configs.[N].lts_group_id
    required    string    body    LTS日志组ID。可通过云日志服务-“查询账号下所有日志组”API接口获取。
  --lts_configs.[N].lts_stream_id
    required    string    body    LTS日志流ID。可通过云日志服务-“查询指定日志组下的所有日志流”API接口获取。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DDS UpdateLtsConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDS UpdateLtsConfig --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "lts_configs": [
      {
        "instance_id": "520c58ba00a3497e97ce0b9604874dd6in02",
        "log_type": "audit_log",
        "lts_group_id": "ec6dc499-1a63-4229-a0c2-a2afa8bcfc95",
        "lts_stream_id": "cae69d2e-378b-41dd-b3c9-3ca1cd5335bc"
      }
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
hcloud DDS UpdateLtsConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
