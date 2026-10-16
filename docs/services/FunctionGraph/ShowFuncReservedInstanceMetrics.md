# ShowFuncReservedInstanceMetrics

查询函数实例使用情况指标。

- 指标单位为分钟：
    当查询时间范围小于1小时,指标周期为1分钟
    当查询时间范围小于1天,指标周期为30分钟
    当查询时间范围大于1天,指标周期为180分钟
- 指标分为如下几类：reservedinstancenum（预留实例使用）、concurrency（实例使用/并发）

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/fgs/functions/{{func_urn}}/instancereports`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --func_urn
    required    string    path    函数的URN，详细解释见FunctionGraph函数模型的描述。
  --limit
    optional    string    query    本次查询最大返回的数据条数，最大值500，默认值100
  --marker
    optional    string    query    本次查询起始位置，默认值0
```

## 请求示例

```bash
hcloud FunctionGraph ShowFuncReservedInstanceMetrics --cli-profile=profileName --project_id=value --func_urn=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instanceNum.[N].timestamp
    integer    时间戳
  instanceNum.[N].value
    number    值
  reservedInstanceNum.[N].timestamp
    integer    时间戳
  reservedInstanceNum.[N].value
    number    值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instanceNum": [
    {
      "timestamp": 1596679200000,
      "value": -1
    },
    {
      "timestamp": 1596682800000,
      "value": 2
    },
    {
      "timestamp": 1596686400000,
      "value": -1
    }
  ],
  "reservedInstanceNum": [
    {
      "timestamp": 1596679200000,
      "value": -1
    },
    {
      "timestamp": 1596682800000,
      "value": 950
    },
    {
      "timestamp": 1596686400000,
      "value": -1
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
