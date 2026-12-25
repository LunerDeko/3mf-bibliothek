from PIL import Image, ImageDraw
S=1024
im=Image.new('RGBA',(S,S),(0,0,0,0)); d=ImageDraw.Draw(im)
d.rounded_rectangle((24,24,S-24,S-24),radius=220,fill=(36,36,40,255))
cx,cy,a,h=512,512,330,190
top=[(cx,cy-2*h),(cx+a,cy-h),(cx,cy),(cx-a,cy-h)]
left=[(cx-a,cy-h),(cx,cy),(cx,cy+2*h),(cx-a,cy+h)]
right=[(cx+a,cy-h),(cx,cy),(cx,cy+2*h),(cx+a,cy+h)]
d.polygon(top,fill=(60,220,120)); d.polygon(left,fill=(0,174,66)); d.polygon(right,fill=(0,122,48))
# Druckschichten
for i in (1,2,3):
    y=i*h*2/4
    d.line([(cx-a,cy-h+y),(cx,cy+y),(cx+a,cy-h+y)],fill=(36,36,40),width=30,joint='curve')
im.save('icon.png')
im.resize((256,256),Image.LANCZOS).save('preview.png')
im.save('app.ico',sizes=[(16,16),(20,20),(24,24),(32,32),(40,40),(48,48),(64,64),(128,128),(256,256)])
