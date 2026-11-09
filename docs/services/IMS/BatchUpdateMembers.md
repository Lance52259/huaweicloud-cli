# BatchUpdateMembers

该接口为扩展接口，主要用于用户接受或者拒绝多个共享镜像时批量更新镜像成员的状态。
该接口为异步接口，返回job_id说明任务下发成功，查询异步任务状态，如果是success说明任务执行成功，如果是failed说明任务执行失败。如何查询异步任务，请参见异步任务查询。

- 云服务：IMS（IMS）
- 接口版本：v2
- 请求方式：`PUT /v1/cloudimages/members`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --images.[N]
    required    array<string>    body    镜像ID列表。
  --project_id
    required    string    body    项目ID。
  --status
    required    string    body    镜像成员的状态。
    取值如下：
    accepted：表示接受共享镜像。接受后，该镜像在用户镜像列表中可见，用户可以使用该镜像创建云服务器。
    rejected：表示拒绝共享镜像。拒绝后，该镜像在用户镜像列表中不可见，但是，用户仍然可以使用该镜像创建云服务器。
  --vault_id
    optional    string    body    存储库ID。
    如果是通过CBR创建的整机镜像，则在接受该共享镜像时，为必选参数，需传入该值。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IMS BatchUpdateMembers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IMS BatchUpdateMembers --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "images": [
      {}
    ],
    "project_id": "edc89b490d7d4392898e19b2deb34797",
    "status": "accepted",
    "vault_id": "string"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IMS BatchUpdateMembers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    异步任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "edc89b490d7d4392898e19b2deb34797"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
