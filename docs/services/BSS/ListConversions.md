# ListConversions

伙伴在伙伴销售平台上查询度量单位的进制转换信息，用于不同度量单位之间的转换。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`GET /v2/bases/conversions`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言，字段预留。默认zh_CN，枚举：zh_CN：中文 en_US：英文
  --measure_type
    optional    integer    query    度量类型。度量类型。1：货币 2：时长 3：流量 4：数量 7：容量 9：行数 10：周期 11：频率 12：个数 16：带宽速率 19：带宽速率（1000进制） 20：性能测试用量 27：核数*时长 28：内存*时长 29：IOPS*时长 30：吞吐量*时长 31：个/时长 40：流量（1000进制） 41：1K Tokens 98：缓存带宽x时长 104：tokens 108：数量*时长 此参数不携带或携带值为空或携带值为null时，不作为筛选条件；不支持携带值为空串。
```

## 请求示例

```bash
hcloud BSS ListConversions --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  conversions.[N].measure_id
    integer    度量单位ID。 例如：10表示GB。
  conversions.[N].ref_measure_id
    integer    转换后的度量单位ID。 例如：11表示MB。
  conversions.[N].conversion_ratio
    integer    度量单位和转换后的度量单位之间的转换比率。 例如： 度量单位为GB，转换度量单位为MB时，转换比率为1024，两者之间的转换公式为：1GB=1024MB。
  conversions.[N].measure_type
    integer    度量类型。1：货币 2：时长 3：流量 4：数量 7：容量 9：行数 10：周期 11：频率 12：个数 16：带宽速率 19：带宽速率（1000进制）20：性能测试用量 27：核数*时长 28：内存*时长 29：IOPS*时长 30：吞吐量*时长 31：个/时长 40：流量（1000进制）41：1K Tokens 98：缓存带宽x时长 104：tokens 108：数量*时长
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "conversions": [
    {
      "conversion_ratio": 1024,
      "measure_id": 10,
      "measure_type": 3,
      "ref_measure_id": 11
    },
    {
      "conversion_ratio": 1440,
      "measure_id": 0,
      "measure_type": 2,
      "ref_measure_id": 5
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
