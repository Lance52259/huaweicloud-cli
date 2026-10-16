# ShowDefaultProjectPermission

获取当前项目默认角色权限矩阵信息

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`GET /v1/job/project/default-permission`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --job_id
    required    string    query    构建的任务ID；
    编辑构建任务时，浏览器URL末尾的32位数字、字母组合的字符串。
  --project_id
    required    string    query    CodeArts项目ID，32位数字、小写字母组合。
```

## 请求示例

```bash
hcloud CodeArtsBuild ShowDefaultProjectPermission --cli-profile=profileName --job_id=value --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.[N].role_id
    integer    角色ID
  result.[N].role_name
    string    角色名
  result.[N].is_copy
    boolean    是否有复制任务权限
  result.[N].is_delete
    boolean    是否有删除任务权限
  result.[N].is_execute
    boolean    是否有执行任务权限
  result.[N].is_forbidden
    boolean    是否有禁用任务权限
  result.[N].is_manager
    boolean    是否有管理任务权限
  result.[N].is_modify
    boolean    是否有修改任务权限
  result.[N].is_view
    boolean    是否有查看任务权限
  error
    string    返回错误信息
  status
    string    返回状态信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": null,
  "result": [
    {
      "is_copy": true,
      "is_delete": true,
      "is_execute": true,
      "is_forbidden": true,
      "is_manager": true,
      "is_modify": false,
      "is_view": true,
      "role_id": -1,
      "role_name": "project_admin"
    }
  ],
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
