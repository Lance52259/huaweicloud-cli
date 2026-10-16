# ListElasticCloudPhoneImages

查询弹性云手机实例最新可用的公共镜像

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/elastic-cloud-phone-images`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    每页返回的资源个数。取值范围：1~100（默认值为100），一般设置为10、20、50。
  --marker
    optional    string    query    分页标记。
  --os_type
    optional    string    query    操作系统类型
  --os_version
    optional    string    query    操作系统版本
```

## 请求示例

1. 执行 `hcloud CPH ListElasticCloudPhoneImages --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPH ListElasticCloudPhoneImages --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "os_type": "value",
    "os_version": "value"
  }
}
```

```bash
hcloud CPH ListElasticCloudPhoneImages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID
  images.[N].id
    string    镜像ID
  images.[N].name
    string    镜像名称
  images.[N].os_type
    string    操作系统类型
  images.[N].os_version
    string    操作系统版本
  images.[N].create_time
    string    创建时间， 时间格式为UTC，YYYY-MM-DDTHH:MM:SSZ
  page_info.next_marker
    string    返回下一页查询地址。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "images": [
    "string"
  ],
  "page_info": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
