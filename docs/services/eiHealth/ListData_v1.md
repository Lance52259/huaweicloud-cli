# ListData

查询指定目录下的数据列表，如果不指定默认查询根目录

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/datas`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --eihealth_project_id
    required    string    path    平台项目ID，您可以在平台单击所需的项目名称，进入项目设置页面查看。
  --limit
    optional    integer    query    限制量，单次查询总量，必须由数字组成，默认为100，取值范围[1,1000]
  --marker
    optional    string    query    开始标签
  --offset
    optional    integer    query    偏移量，查询起始偏移，必须由数字组成，默认为0，取值范围[0,100000000]
  --path
    optional    string    query    指定文件夹（项目名称:/路径）
  --search_key
    optional    string    query    查询关键词
  --sort_dir
    optional    string    query    降序或升序（分别对应desc和asc，默认为desc）
  --sort_key
    optional    string    query    排序字段（支持type，create_time）
```

## 请求示例

1. 执行 `hcloud eiHealth ListData/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth ListData/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "eihealth_project_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "offset": 1,
    "path": "value",
    "search_key": "value",
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud eiHealth ListData/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    数据对象（目录，文件）总数量
  datas.[N].path
    string    对象全路径（项目名称:/路径）
  datas.[N].name
    string    名称
  datas.[N].type
    string    -
  datas.[N].size
    integer    大小
  datas.[N].create_time
    string    创建时间
  datas.[N].allowed_operate
    boolean    可操作标记
  datas.[N].deletable
    boolean    可删除标记
  next_marker
    string    下一页开始标签
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "datas": [
    {
      "allowed_operate": true,
      "create_time": "2021-02-01T14:25:34.000+00:00",
      "deletable": true,
      "name": "db_test1.txt",
      "path": "test-project-id:/db_test1.txt",
      "size": 1024,
      "type": "FILE"
    }
  ],
  "next_marker": "text-01"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
