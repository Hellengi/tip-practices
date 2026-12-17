print('MongoDB', db.version());
print(db.notes.find().toArray());
print(db.notes.getIndexes());
