# ChangeSecurityGroup

修改SFS Turbo文件系统绑定的安全组。修改安全组为异步任务，可以通过“查询单个文件系统”返回的子状态字段“sub_status”来判断是否修改安全组状态，子状态为“232”即为修改安全组成功。

- 云服务：SFSTurbo（SFSTurbo）
- 接口版本：v1
- 请求方式：`POST 01 /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --share_id
    required    string    path    文件系统ID
  --change_security_group.security_group_id
    required    string    body    需要修改的目标安全组ID。
```

## 请求示例

```bash
hcloud SFSTurbo ChangeSecurityGroup --cli-profile=profileName --project_id=value --share_id=value --change_security_group.security_group_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  id
    string    SFS Turbo文件系统ID。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "id": "67d4bd5e-7b2f-4c24-9a0b-c0038940c6f8"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
