# ChangeOs

切换边缘实例操作系统，支持边缘实例创建成功后，保持ip、数据盘不变的情况下重装操作系统。

调用该接口后，系统将卸载系统盘，然后使用新镜像重新创建系统盘，并挂载至实例，实现切换操作系统功能。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`POST /v1/cloudservers/{{instance_id}}/change-os`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud IEC ChangeOs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEC ChangeOs --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "image_id": "e215580f-73ad-429d-b6f2-543394746666",
    "key_name": "KeyPair-bda4",
    "metadata": {
      "user_data": "string"
    }
  },
  "path": {
    "instance_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IEC ChangeOs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
