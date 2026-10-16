# ChangeOs

切换边缘实例操作系统，支持边缘实例创建成功后，保持ip、数据盘不变的情况下重装操作系统。

调用该接口后，系统将卸载系统盘，然后使用新镜像重新创建系统盘，并挂载至实例，实现切换操作系统功能。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`POST /v1/cloudservers/{{instance_id}}/change-os`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --instance_id
    required    string    path    边缘实例ID。
  --image_id
    required    string    body    切换系统所使用的新镜像的ID。
  --key_name
    optional    string    body    密钥对名称。
    如果需要使用SSH密钥方式登录边缘实例，请指定已创建密钥的名称。
  --metadata.user_data
    optional    string    body    切换边缘实例操作系统过程中注入的用户数据。
```

## 请求示例

1. 执行 `hcloud IEC ChangeOs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEC ChangeOs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "image_id": "value",
    "key_name": "value",
    "metadata": {
      "user_data": "value"
    }
  },
  "path": {
    "instance_id": "value"
  }
}
```

```bash
hcloud IEC ChangeOs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    提交任务成功后返回的任务ID，用户可以使用该ID对任务执行情况进行查询。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  " job_id": "70a599e0-31e7-49b7-b260-868f441e862b"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
