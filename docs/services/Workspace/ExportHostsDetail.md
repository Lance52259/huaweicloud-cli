# ExportHostsDetail

导出云办公主机列表的详情

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/hosts/export`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --language
    required    string    query    语言。
    
    - zh_CN：中文
    - en_US：英文
  --availability_zone
    optional    string    query    云办公主机所属区域。
  --changes_since
    optional    string    query    过滤指定时间起状态变更的专属主机。
    日期和时间戳的格式为ISO 8601：CCYY-MM-DDThh:mm:ss±hh:mm
    如果包含“hh:mm”值，则将时区作为UTC的偏移量返回。例如，“2015-08-27T09:49:58-05:00”。如果您省略时区，则假定为UTC时区。
  --enterprise_project_id
    optional    string    query    企业项目ID。
  --host_id
    optional    string    query    云办公主机的id。
  --host_type
    optional    string    query    类型。
  --host_type_name
    optional    string    query    云办公主机类型名称。
  --limit
    optional    integer    query    每页显示的数量。
  --marker
    optional    string    query    上一页显示的最后记录的id，与offset同时使用时不生效。
  --name
    optional    string    query    云办公主机名称。
  --offset
    optional    integer    query    用于分页查询，查询的起始记录序号，从0开始。
  --sort_field
    optional    string    query    排序字段名称，需要结合sort_type字段一起使用。
    - instance_total 云办公主机上的实例总数
    - available_vcpus 云办公主机可用的vCPU核数
    - available_memory 云办公主机可用的内存大小
  --sort_type
    optional    string    query    排序类型，默认升序，需要结合sort_field字段一起使用。
    - ASC 升序。
    - DESC 降序。
  --state
    optional    string    query    云办公主机状态，available-可用的，fault-错误的，released-释放的。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace ExportHostsDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ExportHostsDetail --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "availability_zone": "value",
    "changes_since": "value",
    "enterprise_project_id": "value",
    "host_id": "value",
    "host_type": "value",
    "host_type_name": "value",
    "language": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "offset": 1,
    "sort_field": "value",
    "sort_type": "value",
    "state": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace ExportHostsDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    任务id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
