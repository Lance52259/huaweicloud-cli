# CreateShareFolder

创建共享存储目录。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/persistent-storages/{{storage_id}}/actions/create-share-folder`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --storage_id
    required    string    path    WKS存储ID。
  --folder_name
    optional    string    body    - 仅支持创建单层级的文件夹。
    - 单个文件夹名称仅支持以下字符: 英文字母、数字、空格、下划线、中划线。
    - 名称不能超过32字符。
    - 不能为全空格或者以空格开头。
```

## 请求示例

```bash
hcloud WorkspaceApp CreateShareFolder --cli-profile=profileName --project_id=value --storage_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  storage_claim_id
    string    WKS存储目录声明ID。
  folder_path
    string    存储对象路径。
    注: path是对象在系统中的完整路径。
    例如系统中存在如下目录结构的数据。
    SFS-Tmp:
    └─shares
      ├─image
      └─video
    image的路径: shares/image/
    video的路径: shares/video/
  delimiter
    string    路径分隔符。
  claim_mode
    string    存储声明的类型：
    * `USER` -  用户目录
    * `SHARE` - 共享目录
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "claim_mode": "SHARE",
  "delimiter": "/",
  "folder_path": "shares/video/",
  "storage_claim_id": 569314983280640000
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
