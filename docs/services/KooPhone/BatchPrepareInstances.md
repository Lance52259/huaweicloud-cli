# BatchPrepareInstances

实例批量准备。
调用此api的前提条件是租户需要先购买koophone云手机实例。
调用该接口后，当前实例会被准备到可以串流的状态。

- 云服务：KooPhone（KooPhone）
- 接口版本：v1
- 请求方式：`POST /v1/instances/prepare`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --instance_ids.[N]
    required    array<string>    body    实例列表
  --user_id
    required    string    body    用户id
```

## 请求示例

1. 执行 `hcloud KooPhone BatchPrepareInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooPhone BatchPrepareInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "instance_ids": [
      {}
    ],
    "user_id": "value"
  }
}
```

```bash
hcloud KooPhone BatchPrepareInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    响应码，错误码规范KooPhone.API.1001，数字递增
  error_msg
    string    响应描述
  data.status_list.[N].instance_id
    string    实例id
  data.status_list.[N].status
    integer    云机状态（0：已就绪，1：待还原，2：待分配，3：备份中，4：重置中，5：重启中，6：正常离线，7：换机中，8：到期备份恢复中，9：到期备份恢复失败，10：设备维护中）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "status_list": [
      {
        "instance_id": "a44uhlf7",
        "status": 0
      },
      {
        "instance_id": "efjy72gs",
        "status": 1
      }
    ]
  },
  "error_code": "0",
  "error_msg": "ok"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
