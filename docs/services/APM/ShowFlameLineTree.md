# ShowFlameLineTree



- 云服务：APM（APM）
- 接口版本：v1
- 请求方式：`POST /v1/apm2/openapi/view/profiling/flame-line-tree`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-business-id
    required    integer    header    应用id。
  --api
    required    string    body    api的url,比如: GET_/user/{id}
  --from
    required    integer    body    开始时间，比如1704271204595
  --instance_id
    required    integer    body    实例id
  --region
    required    string    body    实例所在区域
  --to
    required    integer    body    结束时间, 比如1704275169491
  --type
    required    string    body    数据类型, CPU 或者 LATENCY
```

## 请求示例

1. 执行 `hcloud APM ShowFlameLineTree --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APM ShowFlameLineTree --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "api": "value",
    "from": 1,
    "instance_id": 1,
    "region": "value",
    "to": 1,
    "type": "value"
  }
}
```

```bash
hcloud APM ShowFlameLineTree --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N]
    array<string>    火焰图的数据，是个二维数组
    data[0][0]: self time，方法自己消耗的cpu毫秒时间，不包括方法内部调用其他方法的时间
    data[0][1]: total time, 方法消耗的cpu毫秒时间，包括方法内部调用其他方法的时间
    data[0][2]: 方法的index,对应methods中的数组下标
    data[0][3]: 行号
    data[0][4]: 方法的子节点，就是方法中调用的其他方法
  methods.[N]
    array<string>    调用栈上的方法信息，是个二维数组
    method[0][0]: 方法的唯一id
    method[0][1]: 方法的package包名
    method[0][2]: 方法的class name 类名
    method[0][3]: 方法名
    method[0][4]: 方法的参数列表
    method[0][5]: 方法是否为用户的方法
    method[0][6]: 方法是否为native方法
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"data\":[\n    100,\n    1000,\n    null,\n    [\n      [\n        700,\n        700,\n        0, \n\t30, // 行号\n        []\n      ],\n      [\n        200,\n        200,\n        1,\n\t40, // 行号\n        []\n      ]\n    ]\n  ],\n  \"methods\":[\n    [\n      2, // method id\n      \"com.huawei.foo\",\n      \"SampleService\",\n      \"doService\",\n      \"int,long,String\",\n      true,  // 是否为用户方法\n      false  // 是否为native方法\n    ],\n    [\n      3,\n      \"com.huawei.bar\",\n      \"SampleRemoteCall\",\n      \"sampleCallRemoteProcess\",\n      \"float,int\",\n      true, // 是否为用户方法\n      false // 是否为native方法\n    ]\n  ]}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
