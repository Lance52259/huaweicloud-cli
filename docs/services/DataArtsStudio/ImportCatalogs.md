# ImportCatalogs

用于导入主题。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/design/catalogs/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --X-Project-Id
    optional    string    header    项目ID，获取方法请参见[项目ID和账号ID](projectid_accountid.xml)。
    
    多project场景采用AK/SK认证的接口请求，则该字段必选。
  --action-id
    required    string    query    需要执行的动作。
    枚举值：
      - start-import: 开始导入
  --skip-exist
    optional    boolean    query    是否需要覆盖更新已有的主题。
  --file
    required    file    formData    导入主题用的excel文件，大小必须小于4MB，且行数小于3000行。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ImportCatalogs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ImportCatalogs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "formData": {
    "file": "path/to/file"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "action-id": "value",
    "skip-exist": true
  }
}
```

```bash
hcloud DataArtsStudio ImportCatalogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.uuid
    string    导入接口返回的唯一标识。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "uuid": "fd653968-864b-45f6-9842-2b125d2dbfb9"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "data": {}
}
```
### 错误响应示例（HTTP 401）

```json
{
  "data": {}
}
```
### 错误响应示例（HTTP 403）

```json
{
  "data": {}
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
