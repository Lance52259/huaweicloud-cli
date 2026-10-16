# AddDeployKeyV2

添加部署密钥

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`POST /v2/repositories/{{repository_id}}/deploy-keys`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --repository_id
    required    integer    path    仓库主键id
  --application
    required    string    body    部署使用的SSH密钥的来源
  --can_push
    required    boolean    body    部署使用的SSH密钥是否可以推送代码
  --key
    required    string    body    部署使用的SSH密钥
  --key_title
    required    string    body    部署使用的SSH密钥名称
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo AddDeployKeyV2/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo AddDeployKeyV2/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "application": "value",
    "can_push": true,
    "key": "value",
    "key_title": "value"
  },
  "path": {
    "repository_id": 1
  }
}
```

```bash
hcloud CodeArtsRepo AddDeployKeyV2/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error.code
    string    错误码
  error.message
    string    错误信息
  result.can_push
    boolean    是否允许推送
  result.created_at
    string    部署密钥新建时间
  result.key
    string    部署密钥
  result.key_id
    string    部署密钥id
  result.key_title
    string    部署密钥名称
  status
    string    响应状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "key": "ssh-rsa AAAAB3NzaC1yc2EA*********************************************************U7xcma6HU8nj1E0i46VObWyOONl3gh142BV repo@huawei.com",
    "key_id": "1034546",
    "key_title": "repo@huawei.com"
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
