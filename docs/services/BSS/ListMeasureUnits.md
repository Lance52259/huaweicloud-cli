# ListMeasureUnits

功能描述：查询资源使用量，包年包月资源的时长及金额的度量单位及名称，度量单位类型等。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`GET /v2/bases/measurements`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言。zh_CN：中文en_US：英文缺省为zh_CN。
```

## 请求示例

```bash
hcloud BSS ListMeasureUnits --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  measure_units.[N].measure_id
    integer    度量单位ID。 例如：10表示GB。
  measure_units.[N].measure_name
    string    度量单位的名称，根据查询的语言类型返回结果。 例如：GB。
  measure_units.[N].abbreviation
    string    度量单位名称的英文缩写。 例如：度量单位名称“GB”的英文缩写为“G”。
  measure_units.[N].measure_type
    integer    度量类型。 1：货币2：时长3：流量4：数量6：长度7：容量9：行数10：周期11：频率12：个数15：容量*时长16：带宽速率17：容量时长18：查询速率19：带宽速率（1000进制）20：性能测试用量21：面积22：视频23：吞吐量24：分辨率26：通用资源包抵扣单位27：核数*时长28：内存*时长29：IOPS*时长30：吞吐量*时长31：个/时长40：流量（1000进制）41：1K Tokens82：帧98：缓存带宽x时长
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
