# UpdateIpWhitelistAsync

为指定实例设置IP白名单分组，包含创建、停用、编辑、删除白名单四个功能。返回异步任务jobId，设置白名单分组信息会覆盖掉已有的白名单信息，因此在新增IP白名单分组时，需保留已有的白名单信息后再编辑新的白名单分组信息。
[仅Redis 4.0及以上版本的实例支持设置IP白名单分组，Redis 3.0实例不支持该功能。](tag:dt)

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/instance/{{instance_id}}/whitelist-async`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**：
    实例ID。可通过DCS控制台进入实例详情界面查看。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --enable_whitelist
    required    boolean    body    是否启用白名单（true/false）。
  --whitelist.[N].group_name
    required    string    body    白名单分组名称，每个实例支持创建4个分组。
  --whitelist.[N].ip_list.[N]
    required    array<string>    body    白名单分组下的IP列表,每个实例最多可以添加20个IP地址/地址段。如果有多个，可以用逗号分隔。不支持的IP和地址段：0.0.0.0和0.0.0.0/0
  --instance_id
    optional    string    body    实例ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DCS UpdateIpWhitelistAsync --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCS UpdateIpWhitelistAsync --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "enable_whitelist": true,
    "instance_id": "5560df16-cebf-4473-95c4-d1b573c16e79",
    "whitelist": [
      {
        "group_name": "test001",
        "ip_list": [
          {}
        ]
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DCS UpdateIpWhitelistAsync --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    **参数解释**：
    设置IP白名单任务ID。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "job_id"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
