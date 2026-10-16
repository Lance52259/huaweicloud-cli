# ListDataspaces

获取数据空间列表

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/dataspaces`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
  --dataspace_id
    optional    string    query    数据空间ID
  --dataspace_name
    optional    string    query    dataspace name
  --limit
    optional    integer    query    每页数量
  --offset
    optional    integer    query    第几页
  --sort_dir
    optional    string    query    排序顺序
  --sort_key
    optional    string    query    排序字段
```

## 请求示例

1. 执行 `hcloud SecMaster ListDataspaces/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListDataspaces/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "dataspace_id": "value",
    "dataspace_name": "value",
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud SecMaster ListDataspaces/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    数量
  records.[N].create_by
    string    创建者
  records.[N].create_time
    integer    创建时间
  records.[N].dataspace_id
    string    工作空间ID
  records.[N].dataspace_name
    string    工作空间名称
  records.[N].dataspace_type
    string    数据空间类型；可选值：system-defined(系统预定义)、user-defined(用户自定义)
  records.[N].description
    string    描述
  records.[N].domain_id
    string    账号ID
  records.[N].project_id
    string    项目ID
  records.[N].region_id
    string    region ID
  records.[N].update_by
    string    更新者
  records.[N].update_time
    integer    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 10,
  "records": [
    {
      "create_by": "0642ed520xxxxxxebedb6e57xxxxxxxx",
      "create_time": 1584883694354,
      "dataspace_id": "a00106ba-xxxx-xxxx-8488-xxxxxxxxxxxx",
      "dataspace_name": "dataspace-01",
      "dataspace_type": "system-defined",
      "description": "test dataspace",
      "domain_id": "0531ed520xxxxxxebedb6e57xxxxxxxx",
      "project_id": "2b31ed520xxxxxxebedb6e57xxxxxxxx",
      "region_id": "region_c",
      "update_by": "0642ed520xxxxxxebedb6e57xxxxxxxx",
      "update_time": 1584883694354
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
