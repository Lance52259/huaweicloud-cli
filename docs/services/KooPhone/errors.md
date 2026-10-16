# KooPhone（KooPhone）错误码

该文件为云服务 KooPhone 全部操作的公共错误码表，各操作文档的"常见错误码"均引用本文件。

| 错误码 | HTTP状态码 | 说明 | 处理建议 |
| --- | --- | --- | --- |
| KOOPHONE.API.0000 |  | 实际请求的租户并不存在。 | 检查租户是否存在。 |
| KOOPHONE.API.0001 |  | 没传请求头参数x-tenant-id。 | 检查请求头参数x-tenant-id。 |
| KOOPHONE.API.0002 |  | 没传请求头参数x-request-id。 | 检查请求头x-request-id。 |
| KOOPHONE.API.0004 |  | 请求的参数中项目id实际不存在。 | 检查项目是否存在。 |
| KOOPHONE.API.0005 |  | 没传请求头具体参数。 | 请检查请求头。 |
| KOOPHONE.API.1004 |  | 还没有订阅该服务。 | 请先订阅服务。 |
| KOOPHONE.API.1012 |  | 租户下没有此实例。 | 请检查该实例是否属于租户。 |
| KOOPHONE.API.2001 |  | 没有此cloud app。 | 请检查云app是否存在。 |
| KOOPHONE.API.2002 |  | 这个cloud app还没有被授权。 | 请检查云app是否授权。 |
| KOOPHONE.API.2003 |  | 没有空闲实例。 | 请检查是否存在空闲实例。 |
| KOOPHONE.API.2004 |  | 实例已经被冻结了。 | 请先解冻实例。 |
| KOOPHONE.API.2005 |  | 此实例还在恢复过程中。 | 请等待实例恢复完成。 |
| KOOPHONE.API.2006 |  | 此实例还在备份过程中。 | 请等待实例备份完成。 |
| KOOPHONE.API.3002 |  | sku或者region不存在。 | 请检查sku或者region是否正确。 |
| KOOPHONE.API.3003 |  | 通用实例缺少了操作系统版本。 | 请检查通用实例是否包含操作系统版本。 |
| KOOPHONE.API.3006 |  | 如果请求参数中的period type为月份，则period num的范围应在1-9之间。 | 请检查周期类型和周期范围是否准确。 |
| KOOPHONE.API.3007 |  | 如果请求参数中的period type为年份，则period num的范围应在1-3之间。 | 请检查周期类型和周期范围是否准确。 |
| KOOPHONE.API.4001 |  | 不存在此实例。 | 请检查实例是否存在。 |
| KOOPHONE.API.40010 |  | 订购的实例库存不足。 | 请检查库存是否充足。 |
| KOOPHONE.API.9001 |  | 请求redis，返回一个空值。 | 请检查redis返回值。 |
| KOOPHONE.API.0003 |  | 请求头中的参数x-request-id无效。 | 请检查请求头'x-request-id'是否有效。 |
| KOOPHONE.API.1000 |  | 接口请求参数存在错误，检查请求参数类型或者范围是否跟接口保持一致。 | 检查请求参数类型及范围。 |
| KOOPHONE.API.1002 |  | 要操作的实例列表不属于同一地区，请将请求实例修改为同一地区。 | 修改请求实例为同一个大区。 |
| KOOPHONE.API.1005 |  | 接口请求参数有错误，请求参数中缺少了必要的编码和网络组合。 | 请检查请求参数是否包含所有需要的编码和网络组合。 |
| KOOPHONE.API.3001 |  | 输入实例中的sku参数与band sku不匹配。 | 请检查输入实例sku参数和band sku是否匹配。 |
| KOOPHONE.API.4999 |  | 第三方api调用错误。 | 请检查第三方api。 |
| KOOPHONE.API.5001 |  | 请求参数中的实例是按需实例，不能删除。 | 请检查删除的是否是按需实例。 |
| KOOPHONE.API.6000 |  | 接口请求参数无效。 | 请检查请求参数是否有效。 |
| KOOPHONE.API.1001 |  | 租户没有实例对应的权限，需要检查请求传入的实例ID是否正确。 | 检查请求传入的实例id是否正确。 |
| KOOPHONE.API.1003 |  | 当前租户未经授权，还不能使用API，请联系我们将您添加到白名单。 | 请联系我们将租户添加白名单，给租户授权。 |
| KOOPHONE.API.6001 |  | token失效了，身份验证失败。 | 请检查身份验证。 |
| KOOPHONE.API.6002 |  | Token解析失败。 | 请检查token解析。 |
| KOOPHONE.API.9000 |  | 解密失败。 | 请检查解密是否正确。 |
| KOOPHONE.API.9002 |  | 获取redis锁时失败。 | 请检查获取redis锁。 |
| KOOPHONE.API.9003 |  | 调用第三方api错误。 | 请检查第三方api。 |
| KOOPHONE.API.9999 |  | 未知错误。 | 请联系运营人员检查系统是否正常。 |
| KOOPHONE.API.3008 |  | 请求参数中的fast_install应该为0或1 | 检查请求参数fast_install是否为0或1 |
| KOOPHONE.API.3009 |  | 查询phoneId时报错 | 请检查查询phoneId的接口是否异常 |
| KOOPHONE.API.62006 |  | 应用程序的大小必须是一个数字 | 请检查app包大小是否是数字 |
| KOOPHONE.API.62015 |  | 应用程序包的大小超过限制2G | 请检查app包的大小是否超过限制2G |
| KOOPHONE.API.62016 |  | 单个租户上传的应用包总大小超过上限1T | 请检查单个租户上传的总应用包大小是否超过1T |
| KOOPHONE.API.62017 |  | 下载失败，请检查install_package_url | 请检查请求参数中的install_package_url是否有效 |
| KOOPHONE.API.62019 |  | 安装app失败 | 请检查安装app是否成功 |
| KOOPHONE.API.62010 |  | 云实例异常 | 请检查实例是否正常 |
| KOOPHONE.API.62020 |  | 版本冲突 | 请检查版本是否冲突 |
| KOOPHONE.API.62021 |  | 空间不足 | 请检查待安装的实例空间是否充足 |

