# CreateServiceCatalog

创建服务目录。 根目录编号为0。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/service/servicecatalogs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --Dlm-Type
    optional    string    header    数据服务的版本类型，指定SHARED共享版或EXCLUSIVE专享版。
  --description
    optional    string    body    描述
  --name
    optional    string    body    名称
  --pid
    optional    string    body    父目录编号
```

## 请求示例

1. 执行 `hcloud DataArtsStudio CreateServiceCatalog --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio CreateServiceCatalog --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "name": "value",
    "pid": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio CreateServiceCatalog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  catalog_id
    string    目录编号
  name
    string    名称
  description
    string    描述
  create_time
    integer    创建时间
  create_user
    string    创建者
  update_time
    integer    更新时间
  update_user
    string    更新者
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "catalog_id": "2847131b4d5a26c5bd4bfd9d8f63f577",
  "create_time": 1578284788000,
  "create_user": "张三",
  "description": "this is a demo",
  "name": "demo",
  "update_time": 1578284788000,
  "update_user": "张三"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
