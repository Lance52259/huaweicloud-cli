# UpdateMemberStatus

更新备份共享成员的状态，需要接收方执行此API。

- 云服务：CBR（CBR）
- 接口版本：v1
- 请求方式：`PUT /v3/{{project_id}}/backups/{{backup_id}}/members/{{member_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --backup_id
    required    string    path    备份副本id
  --member_id
    required    string    path    成员id，成员id与项目id为同一个。
  --status
    required    string    body    备份共享状态
  --vault_id
    optional    string    body    共享的备份将存入的存储库，仅支持uuid
    更新member状态的时候，如果是接受，必须传入vault_id，如果是拒绝，则无需
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CBR UpdateMemberStatus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBR UpdateMemberStatus --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "status": "accepted",
    "vault_id": "string"
  },
  "path": {
    "backup_id": "value",
    "member_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CBR UpdateMemberStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  member.status
    string    共享状态
  member.created_at
    string    共享时间，例如:"2020-02-05T10:38:34.209782"
  member.updated_at
    string    更新时间，例如:"2020-02-05T10:38:34.209782"
  member.backup_id
    string    备份副本id
  member.image_id
    string    接受的共享备份副本注册的镜像id
  member.dest_project_id
    string    接受备份共享的项目id
  member.vault_id
    string    目标端接受共享备份的存储库id
  member.id
    string    共享记录id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "member": {
    "backup_id": "17c9acd8-3af3-4401-bab9-ff1cfac15561",
    "created_at": "2020-02-24T09:36:00.479033",
    "dest_project_id": "0761021b8900d2622f38c0115db0b331",
    "id": "824a90b3-c562-448b-ab04-60ea4a97cf60",
    "image_id": null,
    "status": "accepted",
    "updated_at": null,
    "vault_id": "4b27c05b-8ad7-48c6-a886-526666c035f0"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
