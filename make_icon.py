from PIL import Image, ImageDraw
from pathlib import Path
import struct
p=Path(__file__).parent
im=Image.new('RGBA',(256,256));d=ImageDraw.Draw(im)
d.rounded_rectangle((23,9,233,247),radius=36,fill='#1d4b72',outline='#17344c',width=6)
d.rounded_rectangle((42,29,214,96),radius=12,fill='#d9f0e8')
d.rounded_rectangle((53,42,203,83),radius=7,fill='#9cdbce')
for x in (58,111,164):
 for y in (113,156,199):
  d.rounded_rectangle((x,y,x+34,y+28),radius=6,fill='#f3f6fa' if x!=164 else '#f7b45b')
# equal sign on lower right
for y in (209,216):d.line((172,y,190,y),fill='#624015',width=3)
im.save(p/'calculator.ico',sizes=[(16,16),(24,24),(32,32),(48,48),(64,64),(128,128),(256,256)])
b=(p/'calculator.ico').read_bytes();count=struct.unpack_from('<H',b,4)[0]; entries=[];group=bytearray(struct.pack('<HHH',0,1,count))
for i in range(count):
 w,h,cc,res,planes,depth,n,off=struct.unpack_from('<BBBBHHII',b,6+16*i); group+=struct.pack('<BBBBHHIH',w,h,cc,res,planes,depth,n,i+1); entries.append(b[off:off+n])
# A PE resource tree with icon type 3 and group icon type 14, language 1033.
# Generate a split COFF resource; IMGREL relocations are resolved by the Go linker.
lines=['.section .rsrc$01,"dr"','base:']
def directory(name,children):
 lines.append(name+':');lines.append('.long 0,0');lines.append('.short 0,0,0,'+str(len(children)))
 for ident,target,sub in children: lines.append(f'.long {ident}, {target}-base'+(' + 0x80000000' if sub else ''))
directory('root',[(3,'icons',True),(14,'groups',True)])
directory('icons',[(i+1,f'iconlang{i}',True) for i in range(count)])
directory('groups',[(1,'grouplang',True)])
for i in range(count):directory(f'iconlang{i}',[(1033,f'iconentry{i}',False)])
directory('grouplang',[(1033,'groupentry',False)])
for i,x in enumerate(entries+[bytes(group)]):
 label=f'iconentry{i}' if i<count else 'groupentry';lines += [label+':',f'.long data{i}@IMGREL, {len(x)}, 0, 0']
lines += ['.section .rsrc$02,"dr"']
for i,x in enumerate(entries+[bytes(group)]):
 lines += ['.balign 4',f'data{i}:'];lines += ['.byte '+','.join(map(str,x[j:j+32])) for j in range(0,len(x),32)]
(p/'icon_resource.s.txt').write_text('\n'.join(lines)+'\n')
