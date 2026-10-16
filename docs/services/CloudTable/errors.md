# CloudTable（CloudTable）错误码

该文件为云服务 CloudTable 全部操作的公共错误码表，各操作文档的"常见错误码"均引用本文件。

| 错误码 | HTTP状态码 | 说明 | 处理建议 |
| --- | --- | --- | --- |
| CloudTable.0101 | 400 | 由于创建集群的请求为空，导致创建集群失败。 | 检查请求，保证请求不为空。 |
| CloudTable.0102 | 400 | 由于创建集群的集群名称为空，导致创建集群失败。 | 保证集群名称不为空。 |
| CloudTable.0103 | 400 | 由于创建集群的名称不符合约束，导致创建集群失败。 | 创建集群名称符合约束，CloudTable集群名称只包含字母、数字以及中划线，且必须以字母开头，长度为4~64个字符。 |
| CloudTable.0105 | 400 | 创建集群的参数中，vpc_id参数值为空导致创建集群失败。 | 确保请求参数中vpc_id参数值正确无误。 |
| CloudTable.0106 | 400 | vpc_id参数值无效。 | vpc_id从VPC控制台确获取。 |
| CloudTable.0110 | 400 | 存储IO类型不满足要求，满足要求才能正确创建集群。 | storage_type的类型只能是ULTRAHIGH和COMMON。 |
| CloudTable.0111 | 400 | 存储IO类型不满足CloudTable所能满足的存储类型。 | store_type只能是UTLTRAHIGH和COMMON类型。 |
| CloudTable.0112 | 400 | 创建集群参数中enable_openTSDB参数不能为空。 | enable_openTSDB参数值不能为空，false或者true。 |
| CloudTable.0113 | 400 | enable_openTSDB为openTSDB的开关，开关设置的不满足要求。 | enable_openTSDB设置为false或者true。 |
| CloudTable.0122 | 400 | az_code参数为空。 | az_code参数不为空。 |
| CloudTable.0123 | 400 | 可用区参数非法。 | 保证可用区参数合法：字母开头，只包括字母，数字，中划线。 |
| CloudTable.0125 | 400 | 计算单元为空，无法创建集群。 | 计算单元参数为cu_num，建议至少为2个。 |
| CloudTable.0126 | 400 | 计算单元数量不满足要求。 | 计算单元数量至少为2个。 |
| CloudTable.0127 | 400 | NICs列表参数为空。 | NICs列表需要包括net_id和safe_group_id两个参数。 |
| CloudTable.0136 | 400 | TSD单元数量不满足要求。 | TSD单元数量为>=2。 |
| CloudTable.0138 | 400 | lemon计算单元数量参数为空。 | LEMON单元数量不为空。 |
| CloudTable.0139 | 400 | LEMON单元数量不满足要求。 | 如果 "enable_lemon":"true"，则LEMON单元数量>=2。 |
| CloudTable.0141 | 400 | limit 和 offset不能小于0。 | limit 和 offset都必须 >=0。 |
| CloudTable.0143 | 401 | 无操作权限。 | 添加权限或者使用有操作权限的用户。 |
| CloudTable.0107 | 404 | vpc_id参数值不存在，导致创建集群失败。 | 建议从vpc控制台查询对应vpc的vpc_id值，保证vpc_id真实存在。 |
| CloudTable.0124 | 404 | 可用区编码不存在。 | 正确获取可用区编号，例如，"availability_zone": "cn-north-7c"。 |
| CloudTable.0134 | 404 | 安全组不存在。 | 建议从安全组控制台，通过“查看安全组”获取安全组ID，确保其存在。 |
| CloudTable.0170 | 404 | 集群不存在。 | 核实集群是否真实存在。 |
| CloudTable.0140 | 416 | project_id 或者cluster_id检查无效。 | 检查请求的project_id或者cluster_id是否有效。 |
| CloudTable.0135 | 418 | TSD单元数量参数为空。 | TSD单元数量至少是2。 |

