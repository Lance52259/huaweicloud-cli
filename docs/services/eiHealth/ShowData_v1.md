# ShowData

获取指定数据对象的详细信息

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/datas/{{path}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Need-Content
    optional    boolean    header    返回文件内容
  --eihealth_project_id
    required    string    path    平台项目ID，您可以在平台单击所需的项目名称，进入项目设置页面查看。
  --path
    required    string    path    对象全路径（项目名称:|路径）
```

## 请求示例

```bash
hcloud eiHealth ShowData/v1 --cli-profile=profileName --project_id=value --eihealth_project_id=value --path=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  path
    string    对象全路径（项目名称:/路径）
  name
    string    名称
  type
    string    -
  size
    integer    大小
  create_time
    string    创建时间
  content
    string    文件内容
  download_url
    string    下载链接
  allowed_operate
    boolean    可操作标记
  deletable
    boolean    可删除标记
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "allowed_operate": true,
  "create_time": "2021-02-01T14:25:34.000+00:00",
  "download_url": "https://www.hhh.com/db_test1.txt",
  "name": "db_test1.txt",
  "path": "test-project-id:/test.txt",
  "size": 1024,
  "type": "FILE"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
