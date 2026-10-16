# ListDependencies

获取依赖包列表

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/fgs/dependencies`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --dependency_type
    optional    string    query    依赖包类型public：公开,private:私有，all：全部。缺省时查询全量
  --ispublic
    optional    string    query    是否为公共依赖包
  --limit
    optional    string    query    本次查询可获取的依赖包的最大数目，默认为"400"。
  --marker
    optional    string    query    上一次查询依赖包的最后记录位置，默认为"0"。
  --maxitems
    optional    string    query    单次查询最大条数
  --name
    optional    string    query    依赖包名称。
  --runtime
    optional    string    query    FunctionGraph函数的执行环境
    Python2.7: Python语言2.7版本。
    Python3.6: Pyton语言3.6版本。
    Python3.9: Python语言3.9版本。
    Go1.8: Go语言1.8版本。
    Go1.x: Go语言1.x版本。
    Java8: Java语言8版本。
    Java11: Java语言11版本。
    Node.js6.10: Nodejs语言6.10版本。
    Node.js8.10: Nodejs语言8.10版本。
    Node.js10.16: Nodejs语言10.16版本。
    Node.js12.13: Nodejs语言12.13版本。
    Node.js14.18: Nodejs语言14.18版本。
    C#(.NET Core 2.0): C#语言2.0版本。
    C#(.NET Core 2.1): C#语言2.1版本。
    C#(.NET Core 3.1): C#语言3.1版本。
    Custom: 自定义运行时。
    PHP7.3: Php语言7.3版本。
    PHP8.3: Php语言8.3版本。
    http: HTTP函数。
```

## 请求示例

1. 执行 `hcloud FunctionGraph ListDependencies --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud FunctionGraph ListDependencies --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "dependency_type": "value",
    "ispublic": "value",
    "limit": "value",
    "marker": "value",
    "maxitems": "value",
    "name": "value",
    "runtime": "value"
  }
}
```

```bash
hcloud FunctionGraph ListDependencies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  dependencies.[N].id
    string    依赖包ID
  dependencies.[N].owner
    string    依赖包拥有者，public标识为公共依赖包
  dependencies.[N].link
    string    依赖包在obs的存储地址
  dependencies.[N].runtime
    string    FunctionGraph函数的执行环境
    Java8: Java语言8版本。
    Java11: Java语言11版本。
    Java17: Java语言17版本（当前仅支持华北-乌兰察布二零二）
    Python2.7: Python语言2.7版本。
    Python3.6: Pyton语言3.6版本。
    Python3.9: Python语言3.9版本。
    Python3.10: Python语言3.10版本。
    Go1.8: Go语言1.8版本。
    Go1.x: Go语言1.x版本。
    Node.js6.10: Nodejs语言6.10版本。
    Node.js8.10: Nodejs语言8.10版本。
    Node.js10.16: Nodejs语言10.16版本。
    Node.js12.13: Nodejs语言12.13版本。
    Node.js14.18: Nodejs语言14.18版本。
    Node.js16.17: Nodejs语言16.17版本。
    Node.js18.15: Nodejs语言18.15版本。
    C#(.NET Core 2.0): C#语言2.0版本。
    C#(.NET Core 2.1): C#语言2.1版本。
    C#(.NET Core 3.1): C#语言3.1版本。
    C#(.NET Core 6.0): C#语言6.0版本（当前仅支持华北-乌兰察布二零二）。
    Custom: 自定义运行时。
    PHP7.3: Php语言7.3版本。
    PHP8.3: Php语言8.3版本。
    Cangjie1.0：仓颉语言1.0版本。
    http: HTTP函数。
    Custom Image: 自定义镜像函数。
  dependencies.[N].etag
    string    依赖包唯一标志
  dependencies.[N].size
    integer    依赖包大小
  dependencies.[N].name
    string    依赖包名
  dependencies.[N].file_name
    string    依赖包文件名
  dependencies.[N].description
    string    依赖包描述。
  dependencies.[N].version
    integer    依赖包版本号
  dependencies.[N].last_modified
    integer    依赖包更新时间
  next_marker
    integer    下次读取位置
  count
    integer    依赖包总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 43,
  "dependencies": [
    {
      "etag": "35a893d9495b3e22259b2773996bc94d-6",
      "id": "6578de50-9a18-48fa-b84e-b2d36636e433",
      "link": "https://{obs_endpoint}/functionstage-examples/fg_test_pandas_1.1.3.zip",
      "name": "panda1.1.3",
      "owner": "public",
      "runtime": "Python3.6",
      "size": 31009808
    }
  ],
  "next_marker": 43
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
