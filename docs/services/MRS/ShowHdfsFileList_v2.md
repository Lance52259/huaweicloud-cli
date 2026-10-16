# ShowHdfsFileList

在MRS集群中获取指定目录文件列表。

- 云服务：MRS（MRS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/clusters/{{cluster_id}}/files`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID。获取方法，请参见[获取集群ID](https://support.huaweicloud.com/api-mrs/mrs_02_9001.html)。
  --path
    required    string    query    文件目录。
    比如访问“/tmp/test”目录列表，此处必须是目录，整体URI为/v2/{project_id}/clusters/{cluster_id}/files?path=%2Ftmp%2Ftest
    单层目录要遵循以下规则：
    - 不能为空
    - 不能以"."开头或结尾
    - 不能包括下列符号 : :*?"<>|\;&,'`!{}[]$%+
    - 不能超过255个字节
  --limit
    optional    string    query    分页参数，列表当前分页的数量限制，默认为100，最大1000。
  --offset
    optional    string    query    分页参数，表示从该偏移量开始查询文件列表，默认值为1。
  --order
    optional    string    query    列表排序方式，desc为降序，asc为升序，默认值为asc。
  --sort_key
    optional    string    query    列表排序按该属性排序。缺省值：path_suffix
    - path_suffix：文件或目录名称
    - length：文件大小
    - modification_time：修改时间
```

## 请求示例

1. 执行 `hcloud MRS ShowHdfsFileList/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MRS ShowHdfsFileList/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": "value",
    "offset": "value",
    "order": "value",
    "path": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud MRS ShowHdfsFileList/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    文件总数，与分页无关。
  files.[N].path_suffix
    string    文件在当前目录下的后缀，如获取“/tmp”目录，下面的“/tmp/test”文件，此处path_suffix内容为“test”。
  files.[N].owner
    string    文件拥有者。
  files.[N].group
    string    文件属组。
  files.[N].permission
    string    权限信息。
  files.[N].replication
    integer    副本数。
  files.[N].block_size
    integer    块大小。
  files.[N].length
    integer    文件长度。
  files.[N].type
    string    文件类型：
    - FILE：文件
    - DIRECTORY：目录
  files.[N].children_num
    integer    该目录下的文件条目数。
  files.[N].access_time
    integer    文件访问时间。
  files.[N].modification_time
    integer    文件修改时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "files": [
    {
      "access_time": 0,
      "block_size": 0,
      "children_num": 0,
      "group": "hadoop",
      "length": 0,
      "modification_time": 1587179516623,
      "owner": "hdfs",
      "path_suffix": "app-logs",
      "permission": 777,
      "replication": 0,
      "type": "DIRECTORY"
    },
    {
      "access_time": 1587267212761,
      "block_size": 134217728,
      "children_num": 0,
      "group": "hadoop",
      "length": 23666188,
      "modification_time": 1587222156003,
      "owner": "root",
      "path_suffix": "data-m-00000",
      "permission": "644",
      "replication": 3,
      "type": "FILE"
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
