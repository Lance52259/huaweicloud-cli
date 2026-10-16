# CreateGroup

创建代码组

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`POST /v4/{{project_id}}/groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    body    代码组名称
  --description
    optional    string    body    描述
  --parent_id
    optional    integer    body    父级代码组id, 不传默认在项目下创建代码组
  --visibility
    optional    string    body    可见性, private public
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo CreateGroup/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo CreateGroup/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "name": "value",
    "parent_id": 1,
    "visibility": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CodeArtsRepo CreateGroup/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "description": "groupDescription",
  "full_name": "41bcec7bf2c84efea690e987ca98ee40 / g22-8",
  "id": 2111667253,
  "name": "groupName",
  "visibility": "private"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CH.004403",
  "error_msg": "您没有操作权限，请升级权限后重试。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
