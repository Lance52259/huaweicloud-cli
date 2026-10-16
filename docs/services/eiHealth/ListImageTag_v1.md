# ListImageTag

获取指定镜像的tag列表

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/images/{{image_id}}/tags`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --eihealth_project_id
    required    string    path    平台项目ID，您可以在平台单击所需的项目名称，进入项目设置页面查看。
  --image_id
    required    string    path    镜像id
```

## 请求示例

```bash
hcloud eiHealth ListImageTag/v1 --cli-profile=profileName --project_id=value --eihealth_project_id=value --image_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    镜像版本总数
  tags.[N].tag
    string    镜像版本名称
  tags.[N].size
    integer    镜像版本大小
  tags.[N].create_time
    string    镜像版本创建时间
  tags.[N].update_time
    string    镜像版本更新时间
  tags.[N].path
    string    镜像地址
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "tags": [
    {
      "create_time": "2020-12-28T09:36:41Z",
      "path": "swr.cn-north-7.myhuaweicloud.com/namespace/image-name",
      "size": 269325517,
      "tag": "v1.0",
      "update_time": "2020-12-28T09:36:41Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
