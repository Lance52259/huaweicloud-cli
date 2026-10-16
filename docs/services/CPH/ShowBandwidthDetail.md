# ShowBandwidthDetail

查询云手机使用的带宽信息，本接口只适用于使用系统定义网络的服务器。

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cloud-phone/bandwidths`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    每页返回的资源个数。取值范围：1~100（默认值为100），一般设置为10、20、50。
  --offset
    optional    integer    query    偏移量为一个大于等于0整数，表示查询该偏移量后面的所有的资源数，默认值为0。
```

## 请求示例

```bash
hcloud CPH ShowBandwidthDetail --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  band_widths.[N].band_width_name
    string    云手机服务器的带宽名称。
  band_widths.[N].band_width_id
    string    云手机服务器的带宽唯一标识。
  band_widths.[N].band_width_size
    integer    云手机服务器的带宽大小。
  band_widths.[N].band_width_charge_mode
    integer    云手机服务器带宽的计费方式。
    
    - 0：bandwidth, 按带宽计费
    
    - 1：traffic, 按流量计费
  band_widths.[N].band_width_share_type
    integer    云手机服务器的带宽类型。
    
    - 0：per，独享带宽
    - 1：whole，共享带宽
  band_widths.[N].create_time
    string    带宽创建时间，
    
    时间格式为UTC，YYYY-MM-DDTHH:MM:SSZ。
  band_widths.[N].update_time
    string    带宽更新时间，
    
    时间格式为UTC，YYYY-MM-DDTHH:MM:SSZ。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "band_widths": [
    {
      "band_width_id": "70bb40-bef5-0e4a-14b116-a5a527fd7432",
      "band_width_name": "BANDWIDTH_70bb40bef50e4a14b116a5a527fd7432",
      "band_width_share_type": 1,
      "band_width_size": 300,
      "create_time": "2017-10-10T00:00:00Z",
      "update_time": "2018-11-12T00:00:00Z"
    }
  ],
  "request_id": "70bb40bef50e4a14b116a5a527fd7432"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
