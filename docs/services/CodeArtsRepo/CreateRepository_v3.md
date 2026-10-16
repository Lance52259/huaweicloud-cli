# CreateRepository

用指定的名称在指定项目上创建仓库。传入参数：仓库名、模板id、是否导入项目成员、归属项目

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`POST /v1/repositories`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --name
    required    string    body    仓库名称，取值范围：可以输入英文大小写字母、数字、连字符、下划线，且必须以字母开头
  --project_uuid
    required    string    body    指定项目ID，获取方式请参见[获取项目ID](codehub_api_0014.xml)。
  --caller
    optional    string    body    调用者
  --description
    optional    string    body    仓库描述信息
  --enable_readme
    optional    integer    body    是否允许生成README文件
  --gitignore_id
    optional    string    body    根据编程语言生成.gitignore文件
  --group_id
    optional    integer    body    代码组id，代码组首页，Group ID后的数字Id
  --import_members
    optional    integer    body    是否导入项目成员，取值范围：0->不导入项目成员，1->导入项目成员
  --import_url
    optional    string    body    模板仓库的https地址的base64加密
  --license_id
    optional    integer    body    许可证id
  --template_id
    optional    string    body    复制模板的ID
  --visibility_level
    optional    integer    body    仓库状态，取值范围：0->私有，20->公开只读
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo CreateRepository/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo CreateRepository/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "caller": "value",
    "description": "value",
    "enable_readme": 1,
    "gitignore_id": "value",
    "group_id": 1,
    "import_members": 1,
    "import_url": "value",
    "license_id": 1,
    "name": "value",
    "project_uuid": "value",
    "template_id": "value",
    "visibility_level": 1
  }
}
```

```bash
hcloud CodeArtsRepo CreateRepository/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
  result.repository_uuid
    string    创建仓库的UUID
  status
    string    响应状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "repository_uuid": "d161fd00d9194816a455cb3c1d6a783e"
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
