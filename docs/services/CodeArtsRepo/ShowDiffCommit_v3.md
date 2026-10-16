# ShowDiffCommit

根据commit id查询提交差异信息。

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`GET /v2/projects/{{repo_id}}/repository/commits/{{sha}}/diff`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --repo_id
    required    integer    path    仓库短id
  --sha
    required    string    path    commit id，仓库的branch名或tag名
```

## 请求示例

```bash
hcloud CodeArtsRepo ShowDiffCommit/v3 --cli-profile=profileName --repo_id=1 --sha=value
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
  result.[N].old_path
    string    变更前文件路径
  result.[N].new_path
    string    变更后文件路径
  result.[N].a_mode
    string    变更前文件模式
  result.[N].b_mode
    string    变更后文件模式
  result.[N].new_file
    boolean    此次变更是否新增文件
  result.[N].renamed_file
    boolean    此次变更是否重命名文件
  result.[N].deleted_file
    boolean    此次变更是否删除文件
  result.[N].diff
    string    差异信息
  status
    string    响应状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "a_mode": "100644",
      "b_mode": "100644",
      "deleted_file": false,
      "diff": "@@ -1,4 +1,7 @@\n y_mr_0721\n+\n+![CloudIDE成功运行](./image/截图.PNG)\n+\n edwwd\n # css \n **hhrh**\n",
      "new_file": false,
      "new_path": "README.md",
      "old_path": "README.md",
      "renamed_file": false
    }
  ],
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
