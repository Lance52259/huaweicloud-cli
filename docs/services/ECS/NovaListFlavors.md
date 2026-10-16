# NovaListFlavors

查询系统中可用的弹性云服务器规格列表。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`GET /v2.1/{{project_id}}/flavors`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --minDisk
    optional    integer    query    最小的硬盘规格，单位GB，大于等于此规格的都可以查询到。
  --minRam
    optional    integer    query    最小的内存规格，单位MB，大于等于此规格的都可以查询到。
  --sort_dir
    optional    string    query    升序/降序排序，默认值为：asc。可以指定的参数为asc/desc。
  --sort_key
    optional    string    query    排序字段，默认值为：flavorid。
    
    可以指定的其他key为：name、 memory_mb、vcpus、root_gb、flavorid。
```

## 请求示例

1. 执行 `hcloud ECS NovaListFlavors --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ECS NovaListFlavors --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "minDisk": 1,
    "minRam": 1,
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud ECS NovaListFlavors --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  flavors.[N].id
    string    规格ID。
  flavors.[N].links.[N].href
    string    相应资源的链接。
  flavors.[N].links.[N].rel
    string    有三种取值。self：自助链接包含版本链接的资源。立即链接后使用这些链接。bookmark：书签链接提供了一个永久资源的永久链接，该链接适合于长期存储。alternate：备用链接可以包含资源的替换表示形式。例如，OpenStack计算映像可能在OpenStack映像服务中有一个替代表示。
  flavors.[N].name
    string    规格名称。
  flavors_links.[N].href
    string    相应资源的链接。
  flavors_links.[N].rel
    string    对应快捷链接。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "flavors": [
    {
      "descrition": null,
      "id": "4",
      "links": [
        {
          "href": "http://192.168.82.222:8774/v2/9c53a566cb3443ab910cf0daebca90c4/flavors/4",
          "rel": "self"
        },
        {
          "href": "http://192.168.82.222:8774/9c53a566cb3443ab910cf0daebca90c4/flavors/4",
          "rel": "bookmark"
        }
      ],
      "name": "m1.large"
    },
    {
      "id": "5",
      "links": [
        {
          "href": "http://192.168.82.222:8774/v2/9c53a566cb3443ab910cf0daebca90c4/flavors/5",
          "rel": "self"
        },
        {
          "href": "http://192.168.82.222:8774/9c53a566cb3443ab910cf0daebca90c4/flavors/5",
          "rel": "bookmark"
        }
      ],
      "name": "m1.xlarge"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
